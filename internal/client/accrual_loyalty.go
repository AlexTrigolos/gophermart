package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
func (ac *AccrualClient) GetOrderStatus(orderID string) (*AccrualOrder, error) {
	url := fmt.Sprintf("%s/api/orders/%s", ac.baseURL, orderID)

	ac.logger.Info("запрос статуса заказа", zap.String("order", orderID), zap.String("url", url))

	req, err := http.NewRequest(http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Length", "0")

	resp, err := ac.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	ac.logger.Info("запрос к системе вычисления баллов лояльности", zap.String("order", orderID), zap.Int("status", resp.StatusCode))

	switch resp.StatusCode {
	case http.StatusOK:
		return ac.handleOK(resp)
	case http.StatusNoContent:
		return nil, ErrClientNoContent
	case http.StatusTooManyRequests:
		return nil, ac.handleTooManyRequests(resp)
	case http.StatusInternalServerError:
		return nil, ErrClientInternalServerError
	default:
		return nil, ErrClientUnexpectedError
	}
}

func (ac *AccrualClient) handleOK(resp *http.Response) (*AccrualOrder, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var order AccrualOrder
	if err := json.Unmarshal(body, &order); err != nil {
		return nil, err
	}
	return &order, nil
}

func (ac *AccrualClient) handleTooManyRequests(resp *http.Response) *TooManyRequestsError {
	return &TooManyRequestsError{
		RetryAfter: ac.parseRetryAfter(resp.Header.Get("Retry-After")),
		Body:       ErrClientTooManyRequests.Error(),
	}
}

// parseRetryAfter разбирает заголовок Retry-After (секунды). По умолчанию 60с.
func (ac *AccrualClient) parseRetryAfter(h string) time.Duration {
	if h == "" {
		return 60 * time.Second
	}
	if secs, err := strconv.Atoi(h); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	// Можно также поддержать HTTP-date, если нужно.
	return 60 * time.Second
}
