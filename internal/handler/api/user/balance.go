package handler_api_user

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"go.uber.org/zap"
)

type BalanceInfo interface {
	UserBalance(userID string) (*model.UserBalance, error)
}

type Balance struct {
	balance BalanceInfo
	logger  *zap.Logger
}

func NewBalance(balance BalanceInfo, logger *zap.Logger) *Balance {
	return &Balance{balance: balance, logger: logger}
}

func (b *Balance) BalanceHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(auth.CookieName).(string)
	if !ok {
		b.logger.Error("пользователь не авторизован")
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	userBalance, err := b.balance.UserBalance(userID)
	if err != nil {
		b.logger.Error("не удалось получить данные баланса", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(*userBalance); err != nil {
		b.logger.Error("не удалось закодировать ответ", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(buf.Bytes())
}
