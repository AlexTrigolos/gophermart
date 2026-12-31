package handler

import (
	"errors"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"go.uber.org/zap"
)

// WriteError маппит доменные ошибки в HTTP-статусы и пишет ответ.
// Логирует только внутренние ошибки 5xx, клиентские не логирует.
func WriteError(w http.ResponseWriter, logger *zap.Logger, err error) {
	if err == nil {
		return
	}

	// Клиентские ошибки — не логируем
	switch {
	case errors.Is(err, model.ErrNoLoginUser),
		errors.Is(err, service.ErrNotValidPassword):
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return

	case errors.Is(err, service.ErrNotValidOrderID):
		http.Error(w, http.StatusText(http.StatusUnprocessableEntity), http.StatusUnprocessableEntity)
		return

	case errors.Is(err, model.ErrInsufficientFunds):
		http.Error(w, http.StatusText(http.StatusPaymentRequired), http.StatusPaymentRequired)
		return

	case errors.Is(err, model.ErrConflictOrder):
		http.Error(w, http.StatusText(http.StatusConflict), http.StatusConflict)
		return

	case errors.Is(err, model.ErrConflictLogin):
		http.Error(w, http.StatusText(http.StatusConflict), http.StatusConflict)
		return
	}

	// Внутренние ошибки 5xx — логируем
	logger.Error("внутренняя ошибка", zap.Error(err))
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}