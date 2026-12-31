package client

import (
	"errors"
	"fmt"
	"time"
)

var ErrClientNoContent = errors.New("clientNoContent")
var ErrClientTooManyRequests = errors.New("clientTooManyRequests")

var ErrClientUnexpectedError = errors.New("clientUnexpectedError")

// TemporaryError — временная ошибка внешнего сервиса: 5xx или сетевая проблема.
// Такие ответы стоит повторять, а не выбрасывать заказ.
type TemporaryError struct {
	StatusCode int
	Err        error
}

func (e *TemporaryError) Error() string {
	return fmt.Sprintf("временная ошибка системы расчёта: код %d: %v", e.StatusCode, e.Err)
}

func (e *TemporaryError) Unwrap() error { return e.Err }

// PermanentError — постоянная ошибка: 4xx (кроме 429) или некорректный ответ.
// Повторять такие запросы бессмысленно.
type PermanentError struct {
	StatusCode int
	Err        error
}

func (e *PermanentError) Error() string {
	return fmt.Sprintf("постоянная ошибка системы расчёта: код %d: %v", e.StatusCode, e.Err)
}

func (e *PermanentError) Unwrap() error { return e.Err }

// TooManyRequestsError — ошибка 429. Содержит, через сколько можно повторить.
// Клиент НЕ ждёт сам — решение об ожидании принимает вызывающий код.
type TooManyRequestsError struct {
	RetryAfter time.Duration
	Body       string
}

func (e *TooManyRequestsError) Error() string {
	return e.Body + " " + e.RetryAfter.String()
}
