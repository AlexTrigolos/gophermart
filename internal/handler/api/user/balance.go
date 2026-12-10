package handler_api_user

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"go.uber.org/zap"
)

type BalanceInfo interface {
	UserBalance(ctx context.Context, userID string) (*model.UserBalance, error)
}

type Balance struct {
	db     BalanceInfo
	logger *zap.Logger
}

func NewBalance(db BalanceInfo, logger *zap.Logger) *Balance {
	return &Balance{db: db, logger: logger}
}

func (b *Balance) BalanceHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(auth.CookieName).(string)
	if !ok {
		b.logger.Error("пользователь не авторизован")
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	userBalance, err := b.db.UserBalance(ctx, userID)
	if err != nil {
		b.logger.Error("не удалось получить данные баланса", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	enc := json.NewEncoder(w)
	if err := enc.Encode(*userBalance); err != nil {
		b.logger.Error("сжатие ответа", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
}
