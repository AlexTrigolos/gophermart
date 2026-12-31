package model

import (
	"context"
	"errors"
	"math/rand"
	"strconv"
	"sync"
	"time"

	"github.com/AlexTrigolos/gophermart/internal/client"
	"go.uber.org/zap"
)

const (
	statusOrderWorkers = 5
	newStatus          = "NEW"
)

type UpdateLoadStatusOrder interface {
	UpdateStatus(ctx context.Context, ids []OrderStatusUpdate) error
	LoadOrdersStatusUpdate(ctx context.Context) ([]string, error)
}
type GetOrderStatus interface {
	GetOrderStatus(ctx context.Context, orderID string) (*client.AccrualOrder, error)
}

type OrderStatusUpdate struct {
	ID      string
	Status  string
	Accrual *float64
}

type StatusOrder struct {
	db           UpdateLoadStatusOrder
	accrual      GetOrderStatus
	logger       *zap.Logger
	doneCh       chan struct{}
	updChan      chan string
	updateOrders map[string]OrderStatusUpdate
	memOrders    map[string]struct{}
	mu           sync.Mutex

	// Общий таймаут для всех воркеров при 429: до какого момента не делать запросы.
	rateLimitMu    sync.Mutex
	rateLimitUntil time.Time

	// Прогресс повторов при временных ошибках: заказ → число подряд ошибок.
	retryMu       sync.Mutex
	retryAttempts map[string]int
}

func NewStatusOrder(doneCh chan struct{}, db UpdateLoadStatusOrder, accrual GetOrderStatus, logger *zap.Logger) (*StatusOrder, chan struct{}, error) {
	finishChan := make(chan struct{})
	statusOrder := &StatusOrder{
		db:            db,
		accrual:       accrual,
		updChan:       make(chan string, 1024),
		logger:        logger,
		doneCh:        doneCh,
		retryAttempts: map[string]int{},
		updateOrders:  map[string]OrderStatusUpdate{},
		memOrders:     map[string]struct{}{},
	}

	orders, err := statusOrder.loadOrders()
	if err != nil {
		close(finishChan)
		return statusOrder, finishChan, err
	}
	go statusOrder.addOrders(orders)
	go statusOrder.runWorkers(finishChan)

	return statusOrder, finishChan, nil
}

func (so *StatusOrder) AddOrder(orderID string) error {
	select {
	case <-so.doneCh:
		return ErrDoneChannelClosed
	case so.updChan <- orderID:
		return nil
	default:
		so.memOrders[orderID] = struct{}{}
		return nil
	}
}

func (so *StatusOrder) addOrders(orders []string) {
	for i := 0; i < len(orders); {
		select {
		case <-so.doneCh:
			return
		case so.updChan <- orders[i]:
			i++
		default:
			so.memOrders[orders[i]] = struct{}{}
		}
	}
}

func (so *StatusOrder) runWorkers(finishChan chan struct{}) {
	var wg sync.WaitGroup

	for range statusOrderWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			delay := time.Duration(0)
			timer := time.NewTimer(delay)
			timerDB := time.NewTimer(10 * time.Second)
			timerMem := time.NewTimer(5 * time.Second)
			defer timer.Stop()
			defer timerDB.Stop()
			defer timerMem.Stop()
			for {
				select {
				case <-so.doneCh:
					so.updateDB()
					return
				case <-timer.C:
					// Проверяем общий rate limit: если другие воркеры получили 429, ждём.
					if !so.isRateLimitExpired() {
						delay = time.Second // подождём секунду и проверим снова
						timer.Reset(delay)
						continue
					}

					select {
					case orderID := <-so.updChan:
						d, rateLimited := so.processOrder(orderID)
						delay = d
						if delay == 0 {
							delay = 10 * time.Millisecond
						}
						if rateLimited {
							so.setRateLimit(d)
						}
					default:
						delay = 200 * time.Millisecond
					}
					timer.Reset(delay)
				case <-timerDB.C:
					so.updateDB()
					timerDB.Reset(10 * time.Second)
				case <-timerMem.C:
					so.insertMem()
					timerMem.Reset(5 * time.Second)
				}
			}
		}()
	}

	wg.Wait()
	close(finishChan)
}

// processOrder — вся логика повторов живёт здесь.
func (so *StatusOrder) processOrder(orderID string) (time.Duration, bool) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	order, err := so.accrual.GetOrderStatus(ctx, orderID)

	if err == nil && so.persistStatus(orderID, order) {
		so.resetRetryDelay(orderID)
		return 0, false
	}

	// Постоянная ошибка (4xx кроме 429 или некорректный ответ) — повторять бессмысленно
	var permanent *client.PermanentError
	if errors.As(err, &permanent) {
		so.logger.Error("постоянная ошибка системы расчёта, повтор не поможет",
			zap.String("order", orderID),
			zap.Int("status_code", permanent.StatusCode),
			zap.Error(err),
		)
		so.resetRetryDelay(orderID)
		return 0, false
	}

	// не смогли определить, попробуем позже, добавляем снова в канал
	select {
	case so.updChan <- orderID:
	default:
		so.logger.Warn("очередь полна, заказ будет перезагружен из БД при следующем старте", zap.String("order", orderID))
	}

	if err == nil {
		return 0, false
	}

	// 429 — ждём столько, сколько просит сервер, и повторяем.
	var tooMany *client.TooManyRequestsError
	if errors.As(err, &tooMany) {
		so.logger.Warn("429 от системы расчёта, ждём и повторяем",
			zap.String("order", orderID),
			zap.Duration("retry_after", tooMany.RetryAfter),
		)
		return tooMany.RetryAfter, true
	}

	// Временная ошибка (5xx или сеть) — повторяем с нарастающей паузой и джиттером,
	// чтобы не долбить сервис непрерывным потоком запросов.
	var temporary *client.TemporaryError
	if errors.As(err, &temporary) {
		delay := so.nextRetryDelay(orderID)
		so.logger.Warn("временная ошибка системы расчёта, повторим позже",
			zap.String("order", orderID),
			zap.Error(err),
			zap.Duration("delay", delay),
		)
		return delay, false
	}

	// 204 — заказ не зарегистрирован: добавляем в конец очереди.
	if errors.Is(err, client.ErrClientNoContent) {
		so.logger.Info("заказ не зарегистрирован в системе расчёта", zap.String("order", orderID))
		return 0, false
	}

	so.logger.Error("ошибка получения статуса", zap.String("order", orderID), zap.Error(err))
	return 0, false
}

// retryBackoff — начальные и максимальная паузы повтора при временных ошибках,
// число попыток до сброса прогресса.
const (
	retryBackoffBase    = time.Second
	retryBackoffMax     = time.Minute
	retryBackoffResetAt = 5
)

// nextRetryDelay возвращает паузу с нарастанием (2^n * база, потолок — retryBackoffMax)
// и джиттером до 20%, чтобы воркеры не повторяли запросы синхронно.
// После retryBackoffResetAt подряд ошибок прогресс сбрасывается: заказ не должен
// навсегда застрять на максимальной паузе, если сервис долго недоступен.
func (so *StatusOrder) nextRetryDelay(orderID string) time.Duration {
	so.retryMu.Lock()
	defer so.retryMu.Unlock()

	attempt := so.retryAttempts[orderID]
	if attempt >= retryBackoffResetAt {
		attempt = 0
	}
	so.retryAttempts[orderID] = attempt + 1

	delay := retryBackoffBase << attempt
	if delay > retryBackoffMax || delay <= 0 {
		delay = retryBackoffMax
	}

	// Джиттер: до 20% сверху, чтобы не создавать синхронный поток запросов.
	jitter := time.Duration(rand.Int63n(int64(delay/5) + 1))
	return delay + jitter
}

// resetRetryDelay сбрасывает прогресс повторов после успешного ответа.
func (so *StatusOrder) resetRetryDelay(orderID string) {
	so.retryMu.Lock()
	defer so.retryMu.Unlock()
	delete(so.retryAttempts, orderID)
}

// isRateLimitExpired проверяет, истёк ли общий rate limit для всех воркеров.
func (so *StatusOrder) isRateLimitExpired() bool {
	so.rateLimitMu.Lock()
	defer so.rateLimitMu.Unlock()
	return time.Now().After(so.rateLimitUntil)
}

// setRateLimit устанавливает общий таймаут для всех воркеров при 429.
func (so *StatusOrder) setRateLimit(delay time.Duration) {
	if delay <= 0 {
		return
	}

	so.rateLimitMu.Lock()
	defer so.rateLimitMu.Unlock()

	until := time.Now().Add(delay)
	// Устанавливаем только если новый таймаут позже текущего.
	if until.After(so.rateLimitUntil) {
		so.rateLimitUntil = until
	}
}

func (so *StatusOrder) persistStatus(orderID string, order *client.AccrualOrder) bool {
	so.mu.Lock()
	defer so.mu.Unlock()

	status := string(order.Status)
	if status == string(client.StatusRegistered) {
		status = newStatus
	}

	// Обновляем только если заказ ещё не завершён (не PROCESSED).
	if existing, ok := so.updateOrders[orderID]; ok && existing.Status == string(client.StatusProcessed) {
		return true // уже завершён, не обновляем
	}

	so.updateOrders[orderID] = OrderStatusUpdate{
		ID:      orderID,
		Status:  status,
		Accrual: order.Accrual,
	}

	if order.Status == client.StatusRegistered || order.Status == client.StatusProcessing {
		return false
	}
	return true
}

func (so *StatusOrder) updateDB() {
	// Забираем пачку под мьютексом, отпускаем его на время запроса к БД.
	so.mu.Lock()
	if len(so.updateOrders) == 0 {
		so.mu.Unlock()
		return
	}

	// Копируем ключи и значения, чтобы освободить мапу для новых записей.
	updates := make([]OrderStatusUpdate, 0, len(so.updateOrders))
	keys := make([]string, 0, len(so.updateOrders))
	for id, update := range so.updateOrders {
		updates = append(updates, update)
		keys = append(keys, id)
	}
	savedMap := so.updateOrders
	so.updateOrders = make(map[string]OrderStatusUpdate)
	so.mu.Unlock()

	// Теперь можно работать с БД, не блокируя других воркеров.
	var lastErr error
	for i := range 3 {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err := so.db.UpdateStatus(ctx, updates)
		cancel()

		if err != nil {
			lastErr = err
			so.logger.Error("не удалось сохранить статус заказа попытка: "+strconv.Itoa(i+1), zap.Error(err))
			continue
		}

		// Успех: очищаем только те записи, которые были отправлены,
		// если они ещё не обновлены новыми данными.
		so.mu.Lock()
		for _, id := range keys {
			// Если запись не менялась после сохранения — удаляем.
			if current, ok := savedMap[id]; ok {
				if newUpdate, stillExists := so.updateOrders[id]; !stillExists ||
					newUpdate.Status == current.Status && newUpdate.Accrual == current.Accrual {
					delete(so.updateOrders, id)
				}
			}
		}
		so.mu.Unlock()
		return // успех, выходим
	}

	// Все попытки неудачны: возвращаем записи обратно для повтора.
	so.mu.Lock()
	for id, update := range savedMap {
		// Не перезаписываем, если заказ уже обновлён новыми данными.
		if _, exists := so.updateOrders[id]; !exists {
			so.updateOrders[id] = update
		}
	}
	so.mu.Unlock()

	if lastErr != nil {
		so.logger.Error("все попытки сохранения статуса не удались", zap.Error(lastErr))
	}
}

func (so *StatusOrder) loadOrders() ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	orders, err := so.db.LoadOrdersStatusUpdate(ctx)
	if err != nil {
		return nil, err
	}
	return orders, nil
}

func(so *StatusOrder) insertMem() {
	for orderID := range so.memOrders {
		select {
		case <-so.doneCh:
			return
		case so.updChan <- orderID:
			delete(so.memOrders, orderID)
		default:
			return
		}
	}
}