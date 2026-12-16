package handler_api_user

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"go.uber.org/zap"
)

type WithdrawalsInfo interface {
	UserWithdrawals(userID string) ([]model.UserWithdrawal, error)
}

type GetWithdrawals struct {
	withdrawals WithdrawalsInfo
	logger      *zap.Logger
}

func NewGetWithdrawals(withdrawals WithdrawalsInfo, logger *zap.Logger) *GetWithdrawals {
	return &GetWithdrawals{withdrawals: withdrawals, logger: logger}
}

func (gw *GetWithdrawals) GetWithdrawalsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(auth.CookieName).(string)
	if !ok {
		gw.logger.Error("не установлено значение user_id в контексте")
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	withdrawals, err := gw.withdrawals.UserWithdrawals(userID)
	if err != nil {
		gw.logger.Error("не удалось получить список списаний", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// списаний нет — по спецификации отвечаем 204 без тела
	if len(withdrawals) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(withdrawals); err != nil {
		gw.logger.Error("не удалось закодировать ответ", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(buf.Bytes())
}
