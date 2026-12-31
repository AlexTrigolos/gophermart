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

type WithdrawalsInfo interface {
	UserWithdrawals(ctx context.Context, userID string) ([]model.UserWithdrawal, error)
}

type WithdrawalsSerializer interface {
	Serialize(w http.ResponseWriter, buf bytes.Buffer)
}

type GetWithdrawals struct {
	withdrawals WithdrawalsInfo
	serializer  WithdrawalsSerializer
	logger      *zap.Logger
}

func NewGetWithdrawals(withdrawals WithdrawalsInfo, logger *zap.Logger) *GetWithdrawals {
	return &GetWithdrawals{withdrawals: withdrawals, serializer: serializerapiuser.NewWithdrawalsSerializer(), logger: logger}
}

func (gw *GetWithdrawals) GetWithdrawalsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUser(r.Context())
	if !ok {
		gw.logger.Error("не установлено значение user_id в контексте")
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	withdrawals, err := gw.withdrawals.UserWithdrawals(ctx, userID)

	if err != nil {
		handler.WriteError(w, gw.logger, err)
		return
	}

	// заказов нет — по спецификации отвечаем 204 без тела
	if len(withdrawals) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(withdrawals); err != nil {
		handler.WriteError(w, gw.logger, err)
		return
	}

	gw.serializer.Serialize(w, buf)
}
