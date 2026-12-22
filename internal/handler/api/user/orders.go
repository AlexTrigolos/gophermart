package handlerapiuser

import (
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
	serializerapiuser "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"go.uber.org/zap"
)

type OrdersInfo interface {
	GetOrders(userID string) ([]model.UserOrder, error)
}

type OrdersSerializer interface {
	Serialize(w http.ResponseWriter, userOrders []model.UserOrder, err error)
}

type GetOrders struct {
	orders     OrdersInfo
	serializer OrdersSerializer
	logger     *zap.Logger
}

func NewGetOrders(orders OrdersInfo, logger *zap.Logger) *GetOrders {
	return &GetOrders{orders: orders, serializer: serializerapiuser.NewOrdersSerializer(logger), logger: logger}
}

func (o *GetOrders) GetOrdersHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(auth.CookieName).(string)
	if !ok {
		o.logger.Error("не установлено значение user_id в контексте")
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	userOrders, err := o.orders.GetOrders(userID)

	o.serializer.Serialize(w, userOrders, err)
}
