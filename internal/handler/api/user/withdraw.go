package handler_api_user

import (
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/form"
	serializer_api_user "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"go.uber.org/zap"
)

type WithdrawService interface {
	Withdraw(userID, orderID string, sum float64) error
}

type WithdrawSerializer interface {
	Serialize(w http.ResponseWriter, err error)
}

type Withdraw struct {
	withdraw   WithdrawService
	serializer WithdrawSerializer
	logger     *zap.Logger
}

func NewWithdraw(withdraw WithdrawService, logger *zap.Logger) *Withdraw {
	return &Withdraw{withdraw: withdraw, serializer: serializer_api_user.NewWithdrawSerializer(logger), logger: logger}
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

	wd.serializer.Serialize(w, err)
}
