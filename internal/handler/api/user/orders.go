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

type OrdersInfo interface {
	GetOrders(ctx context.Context, userID string) ([]model.UserOrder, error)
}

type OrdersSerializer interface {
	Serialize(w http.ResponseWriter, buf bytes.Buffer)
}

type GetOrders struct {
	orders     OrdersInfo
	serializer OrdersSerializer
	logger     *zap.Logger
}

func NewGetOrders(orders OrdersInfo, logger *zap.Logger) *GetOrders {
	return &GetOrders{orders: orders, serializer: serializerapiuser.NewOrdersSerializer(), logger: logger}
}

func (o *GetOrders) GetOrdersHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUser(r.Context())
	if !ok {
		o.logger.Error("не установлено значение user_id в контексте")
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	userOrders, err := o.orders.GetOrders(ctx, userID)
	if err != nil {
		handler.WriteError(w, o.logger, err)
		return
	}

	// заказов нет — по спецификации отвечаем 204 без тела
	if len(userOrders) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(userOrders); err != nil {
		handler.WriteError(w, o.logger, err)
		return
	}

	o.serializer.Serialize(w, buf)
}
