package model

import (
	"context"
	"errors"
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
	GetOrderStatus(orderID string) (*client.AccrualOrder, error)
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
	updateOrders []OrderStatusUpdate
	mu           sync.Mutex
}

func NewStatusOrder(doneCh chan struct{}, db UpdateLoadStatusOrder, accrual GetOrderStatus, logger *zap.Logger) (*StatusOrder, chan struct{}, error) {
	finishChan := make(chan struct{})
	statusOrder := &StatusOrder{
		db:      db,
		accrual: accrual,
		updChan: make(chan string, 1024),
		logger:  logger,
		doneCh:  doneCh,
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
	default:
		select {
		case so.updChan <- orderID:
			return nil
		default:
			return ErrChannelFull
		}
	}
}

func (so *StatusOrder) addOrders(orders []string) {
	for i := 0; i < len(orders); {
		select {
		case <-so.doneCh:
			return
		default:
			so.updChan <- orders[i]
			i++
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
			defer timer.Stop()
			defer timerDB.Stop()
			for {
				select {
				case <-so.doneCh:
					so.updateDB(true)
					return
				case <-timer.C:
					select {
					case orderID := <-so.updChan:
						delay = so.processOrder(orderID)
						if delay == 0 {
							delay = 10 * time.Millisecond
						}
					default:
						delay = 200 * time.Millisecond
					}
					timer.Reset(delay)
				case <-timerDB.C:
					so.updateDB(false)
					timerDB.Reset(10 * time.Second)
				}
			}
		}()
	}

	wg.Wait()
	close(finishChan)
}

// processOrder — вся логика повторов живёт здесь.
func (so *StatusOrder) processOrder(orderID string) time.Duration {
	order, err := so.accrual.GetOrderStatus(orderID)

	if err == nil && so.persistStatus(orderID, order) {
		return 0
	}

	// не смогли определить, попробуем позже, добавляем снова в канал
	select {
	case so.updChan <- orderID:
	default:
		so.logger.Warn("очередь полна, заказ будет перезагружен из БД при следующем старте", zap.String("order", orderID))
	}

	if err == nil {
		return 0
	}

	// 429 — ждём столько, сколько просит сервер, и повторяем.
	var tooMany *client.TooManyRequestsError
	if errors.As(err, &tooMany) {
		so.logger.Warn("429 от системы расчёта, ждём и повторяем",
			zap.String("order", orderID),
			zap.Duration("retry_after", tooMany.RetryAfter),
		)
		return tooMany.RetryAfter
	}

	// 500 — можно повторить с небольшой паузой.
	if errors.Is(err, client.ErrClientInternalServerError) {
		so.logger.Warn("500 от системы расчёта, повтор",
			zap.String("order", orderID),
		)
		return 2 * time.Second
	}

	// 204 — заказ не зарегистрирован: добавляем в конец очереди.
	if errors.Is(err, client.ErrClientNoContent) {
		so.logger.Info("заказ не зарегистрирован в системе расчёта", zap.String("order", orderID))
		return 0
	}

	so.logger.Error("ошибка получения статуса", zap.String("order", orderID), zap.Error(err))
	return 0
}

func (so *StatusOrder) persistStatus(orderID string, order *client.AccrualOrder) bool {
	so.mu.Lock()
	defer so.mu.Unlock()

	status := string(order.Status)
	if status == string(client.StatusRegistered) {
		status = newStatus
	}
	so.updateOrders = append(so.updateOrders, OrderStatusUpdate{
		ID:      orderID,
		Status:  status,
		Accrual: order.Accrual,
	})

	if order.Status == client.StatusRegistered || order.Status == client.StatusProcessing {
		return false
	}
	return true
}

func (so *StatusOrder) updateDB(compulsorily bool) {
	so.mu.Lock()
	defer so.mu.Unlock()

	if !compulsorily && len(so.updateOrders) < 1 { // < 1000
		return
	}
	// Много воркеров и мы не хотим что все после первого отрабатывали пустой при принудительном завершении
	if len(so.updateOrders) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := so.db.UpdateStatus(ctx, so.updateOrders); err != nil {
		so.logger.Error("не удалось сохранить статус заказа", zap.Error(err))
		return
	}
	so.updateOrders = []OrderStatusUpdate{}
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
