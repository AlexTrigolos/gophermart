package handler_api_user

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"go.uber.org/zap"
)

type OrdersInfo interface {
	GetOrders(userID string) ([]model.UserOrder, error)
}

type GetOrders struct {
	orders OrdersInfo
	logger *zap.Logger
}

func NewGetOrders(orders OrdersInfo, logger *zap.Logger) *GetOrders {
	return &GetOrders{orders: orders, logger: logger}
}

func (o *GetOrders) GetOrdersHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(auth.CookieName).(string)
	if !ok {
		o.logger.Error("не установлено значение user_id в контексте")
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	userOrders, err := o.orders.GetOrders(userID)
	if err != nil {
		o.logger.Error("не удалось получить список заказов", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// заказов нет — по спецификации отвечаем 204 без тела
	if len(userOrders) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(userOrders); err != nil {
		o.logger.Error("не удалось закодировать ответ", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(buf.Bytes())
}
