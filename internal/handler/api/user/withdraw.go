package handlerapiuser

import (
	"context"
	"net/http"
	"time"

	"github.com/AlexTrigolos/gophermart/internal/config/middleware"
	"github.com/AlexTrigolos/gophermart/internal/form"
	"github.com/AlexTrigolos/gophermart/internal/handler"
	serializerapiuser "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"go.uber.org/zap"
)

type WithdrawService interface {
	Withdraw(ctx context.Context, userID, orderID string, sum float64) error
}

type WithdrawSerializer interface {
	Serialize(w http.ResponseWriter)
}

type Withdraw struct {
	withdraw   WithdrawService
	serializer WithdrawSerializer
	logger     *zap.Logger
}

func NewWithdraw(withdraw WithdrawService, logger *zap.Logger) *Withdraw {
	return &Withdraw{withdraw: withdraw, serializer: serializerapiuser.NewWithdrawSerializer(), logger: logger}
}

func (wd *Withdraw) WithdrawHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUser(r.Context())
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

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err := wd.withdraw.Withdraw(ctx, userID, reqWithdraw.Order, reqWithdraw.Sum)
	if err != nil {
		handler.WriteError(w, wd.logger, err)
		return
	}

	wd.serializer.Serialize(w)
}
