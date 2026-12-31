package handlerapiuser

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/AlexTrigolos/gophermart/internal/config/middleware"
	"github.com/AlexTrigolos/gophermart/internal/handler"
	"github.com/AlexTrigolos/gophermart/internal/model"
	serializerapiuser "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"go.uber.org/zap"
)

type BalanceInfo interface {
	UserBalance(ctx context.Context, userID string) (*model.UserBalance, error)
}

type BalanceSerializer interface {
	Serialize(w http.ResponseWriter, balance bytes.Buffer)
}

type Balance struct {
	balance    BalanceInfo
	serializer BalanceSerializer
	logger     *zap.Logger
}

func NewBalance(balance BalanceInfo, logger *zap.Logger) *Balance {
	return &Balance{balance: balance, serializer: serializerapiuser.NewBalanceSerializer(), logger: logger}
}

func (b *Balance) BalanceHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUser(r.Context())
	if !ok {
		b.logger.Error("пользователь не авторизован")
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	userBalance, err := b.balance.UserBalance(ctx, userID)
	if err != nil {
		handler.WriteError(w, b.logger, err)
		return
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(userBalance); err != nil {
		handler.WriteError(w, b.logger, err)
		return
	}

	b.serializer.Serialize(w, buf)
}
