package handler_api_user

import (
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
	serializer_api_user "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"go.uber.org/zap"
)

type WithdrawalsInfo interface {
	UserWithdrawals(userID string) ([]model.UserWithdrawal, error)
}

type WithdrawalsSerializer interface {
	Serialize(w http.ResponseWriter, withdrawals []model.UserWithdrawal, err error)
}

type GetWithdrawals struct {
	withdrawals WithdrawalsInfo
	serializer  WithdrawalsSerializer
	logger      *zap.Logger
}

func NewGetWithdrawals(withdrawals WithdrawalsInfo, logger *zap.Logger) *GetWithdrawals {
	return &GetWithdrawals{withdrawals: withdrawals, serializer: serializer_api_user.NewWithdrawalsSerializer(logger), logger: logger}
}

func (gw *GetWithdrawals) GetWithdrawalsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(auth.CookieName).(string)
	if !ok {
		gw.logger.Error("не установлено значение user_id в контексте")
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	withdrawals, err := gw.withdrawals.UserWithdrawals(userID)

	gw.serializer.Serialize(w, withdrawals, err)
}
