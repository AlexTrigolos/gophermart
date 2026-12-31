package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	urlpkg "net/url"
	"strconv"
	"time"

	"go.uber.org/zap"
)

type AccrualStatus string

const (
	StatusRegistered AccrualStatus = "REGISTERED"
	StatusInvalid    AccrualStatus = "INVALID"
	StatusProcessing AccrualStatus = "PROCESSING"
	StatusProcessed  AccrualStatus = "PROCESSED"
)

func knownStatus(status AccrualStatus) bool {
	switch status {
	case StatusRegistered, StatusInvalid, StatusProcessing, StatusProcessed:
		return true
	}
	return false
}

// AccrualOrder — объект ответа системы расчёта начислений.
type AccrualOrder struct {
	Order   string        `json:"order"`
	Status  AccrualStatus `json:"status"`
	Accrual *float64      `json:"accrual,omitempty"`
}

// AccrualClient — HTTP-клиент для системы расчёта начислений.
type AccrualClient struct {
	baseURL string
	client  *http.Client
	logger  *zap.Logger
}

func NewAccrualClient(baseURL string, logger *zap.Logger) *AccrualClient {
	return &AccrualClient{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 30 * time.Second},
		logger:  logger,
	}
}

// GetOrderStatus делает один запрос GET /api/orders/{number} без ретраев и без сна.
func (ac *AccrualClient) GetOrderStatus(ctx context.Context, orderID string) (*AccrualOrder, error) {
	// url.JoinPath убирает лишние слэши, если baseURL заканчивается на /
	url, err := urlpkg.JoinPath(ac.baseURL, "api", "orders", orderID)
	if err != nil {
		return nil, err
	}

	ac.logger.Info("запрос статуса заказа", zap.String("order", orderID), zap.String("url", url))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}

	resp, err := ac.client.Do(req)
	if err != nil {
		return nil, &TemporaryError{Err: err}
	}
	defer resp.Body.Close()

	ac.logger.Info("запрос к системе вычисления баллов лояльности", zap.String("order", orderID), zap.Int("status", resp.StatusCode))

	switch {
	case resp.StatusCode == http.StatusOK:
		order, err := ac.handleOK(resp, orderID)
		if err != nil {
			// Некорректный ответ — постоянная ошибка: повторять её нет смысла.
			return nil, &PermanentError{StatusCode: resp.StatusCode, Err: err}
		}
		return order, nil
	case resp.StatusCode == http.StatusNoContent:
		return nil, ErrClientNoContent
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, ac.handleTooManyRequests(resp)
	case resp.StatusCode >= 500 && resp.StatusCode <= 599:
		return nil, &TemporaryError{StatusCode: resp.StatusCode, Err: fmt.Errorf("код %d", resp.StatusCode)}
	default:
		return nil, &PermanentError{StatusCode: resp.StatusCode, Err: ErrClientUnexpectedError}
	}
}

func (ac *AccrualClient) handleOK(resp *http.Response, orderID string) (*AccrualOrder, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var order AccrualOrder
	if err := json.Unmarshal(body, &order); err != nil {
		return nil, err
	}

	if !knownStatus(order.Status) {
		return nil, fmt.Errorf("неизвестный статус заказа %q: %q", orderID, order.Status)
	}
	if order.Order != orderID {
		return nil, fmt.Errorf("номер заказа в ответе %q не совпадает с запрошенным %q", order.Order, orderID)
	}
	if order.Accrual != nil && (*order.Accrual < 0 || math.IsNaN(*order.Accrual) || math.IsInf(*order.Accrual, 0)) {
		return nil, fmt.Errorf("некорректное начисление %f для заказа %q", *order.Accrual, orderID)
	}

	return &order, nil
}

func (ac *AccrualClient) handleTooManyRequests(resp *http.Response) *TooManyRequestsError {
	return &TooManyRequestsError{
		RetryAfter: ac.parseRetryAfter(resp.Header.Get("Retry-After")),
		Body:       ErrClientTooManyRequests.Error(),
	}
}

// retryAfterMax — потолок паузы по Retry-After: 1 час.
const retryAfterMax = time.Hour

// parseRetryAfter разбирает заголовок Retry-After: целое число секунд или HTTP-дату.
// Пустой заголовок — дефолт 60с без ошибки. Некорректное значение — дефолт 60с
// и запись в лог, чтобы некорректный ответ внешнего сервиса было видно.
func (ac *AccrualClient) parseRetryAfter(h string) time.Duration {
	const defaultRetryAfter = 60 * time.Second

	if h == "" {
		return defaultRetryAfter
	}

	if secs, err := strconv.Atoi(h); err == nil {
		if secs <= 0 {
			ac.logger.Warn("некорректный Retry-After: неположительное значение",
				zap.String("retry_after", h),
			)
			return defaultRetryAfter
		}
		// Умножение в time.Duration переполняется на ~292 лет: ограничиваем сверху.
		if time.Duration(secs)*time.Second > retryAfterMax {
			ac.logger.Warn("слишком большой Retry-After, ограничиваем потолком",
				zap.String("retry_after", h),
				zap.Duration("limit", retryAfterMax),
			)
			return retryAfterMax
		}
		return time.Duration(secs) * time.Second
	}

	// Retry-After может быть HTTP-датой: пауза до этого момента.
	if date, err := http.ParseTime(h); err == nil {
		d := time.Until(date)
		if d <= 0 {
			return 0
		}
		if d > retryAfterMax {
			ac.logger.Warn("слишком большой Retry-After, ограничиваем потолком",
				zap.String("retry_after", h),
				zap.Duration("limit", retryAfterMax),
			)
			return retryAfterMax
		}
		return d
	}

	ac.logger.Warn("некорректный Retry-After, используем значение по умолчанию",
		zap.String("retry_after", h),
		zap.Duration("default", defaultRetryAfter),
	)
	return defaultRetryAfter
}
