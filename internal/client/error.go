package client

import (
	"errors"
	"time"
)

var ErrClientNoContent = errors.New("clientNoContent")
var ErrClientTooManyRequests = errors.New("clientTooManyRequests")
var ErrClientInternalServerError = errors.New("clientInternalServerError")

var ErrClientUnexpectedError = errors.New("clientUnexpectedError")

// TooManyRequestsError — ошибка 429. Содержит, через сколько можно повторить.
// Клиент НЕ ждёт сам — решение об ожидании принимает вызывающий код.
type TooManyRequestsError struct {
	RetryAfter time.Duration
	Body       string
}

func (e *TooManyRequestsError) Error() string {
	return e.Body + " " + e.RetryAfter.String()
}
