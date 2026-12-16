package handler_api_user

import (
	"errors"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/form"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"go.uber.org/zap"
)

type WithdrawService interface {
	Withdraw(userID, orderID string, sum float64) error
}

type Withdraw struct {
	withdraw WithdrawService
	logger   *zap.Logger
}

func NewWithdraw(withdraw WithdrawService, logger *zap.Logger) *Withdraw {
	return &Withdraw{withdraw: withdraw, logger: logger}
}

func (wd *Withdraw) WithdrawHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(auth.CookieName).(string)
	if !ok {
		wd.logger.Error("не установлено значение user_id в контексте")
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	reqWithdraw, formErr := form.ValidateWithdraw(w, r.Body)
	if formErr != nil {
		wd.logger.Error("Валидация не прошла", zap.String("Error", formErr.Text))
		http.Error(w, formErr.Text, formErr.Code)
		return
	}

	err := wd.withdraw.Withdraw(userID, reqWithdraw.Order, reqWithdraw.Sum)
	if errors.Is(err, service.ErrNotValidOrderID) {
		wd.logger.Error("номер заказа не валидный", zap.String("Error", err.Error()), zap.String("order", reqWithdraw.Order))
		http.Error(w, http.StatusText(http.StatusUnprocessableEntity), http.StatusUnprocessableEntity)
		return
	}

	if errors.Is(err, model.ErrInsufficientFunds) {
		wd.logger.Error("недостаточно средств на счету", zap.String("order", reqWithdraw.Order), zap.Float64("sum", reqWithdraw.Sum))
		http.Error(w, http.StatusText(http.StatusPaymentRequired), http.StatusPaymentRequired)
		return
	}

	if err != nil {
		wd.logger.Error("списание не удалось", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
