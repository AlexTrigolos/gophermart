package handler_api_user

import (
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
	serializer_api_user "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"go.uber.org/zap"
)

type BalanceInfo interface {
	UserBalance(userID string) (*model.UserBalance, error)
}

type BalanceSerializer interface {
	Serialize(w http.ResponseWriter, balance *model.UserBalance, err error)
}

type Balance struct {
	balance    BalanceInfo
	serializer BalanceSerializer
	logger     *zap.Logger
}

func NewBalance(balance BalanceInfo, logger *zap.Logger) *Balance {
	return &Balance{balance: balance, serializer: serializer_api_user.NewBalanceSerializer(logger), logger: logger}
}

func (b *Balance) BalanceHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(auth.CookieName).(string)
	if !ok {
		b.logger.Error("пользователь не авторизован")
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	userBalance, err := b.balance.UserBalance(userID)

	b.serializer.Serialize(w, userBalance, err)
}
