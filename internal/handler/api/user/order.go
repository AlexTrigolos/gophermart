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

type PostOrderService interface {
	PostOrder(userID string, orderID string) (bool, bool, error)
}

type PostOrder struct {
	logger       *zap.Logger
	orderService PostOrderService
}

func NewPostOrder(orderService PostOrderService, logger *zap.Logger) *PostOrder {
	return &PostOrder{orderService: orderService, logger: logger}
}

func (po *PostOrder) PostOrderHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(auth.CookieName).(string)
	if !ok {
		po.logger.Error("не установлено значение user_id в контексте")
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	orderID, formErr := form.ValidateOrder(w, r.Body)
	if formErr != nil {
		po.logger.Error("Валидация не прошла", zap.String("Error", formErr.Text))
		http.Error(w, formErr.Text, formErr.Code)
		return
	}

	my, new, err := po.orderService.PostOrder(userID, orderID)

	if errors.Is(err, service.ErrNotValidOrderID) {
		po.logger.Error("номер заказа не валидный", zap.String("Error", err.Error()), zap.String("orderID", orderID))
		http.Error(w, http.StatusText(http.StatusUnprocessableEntity), http.StatusUnprocessableEntity)
		return
	}

	if errors.Is(err, model.ErrChannelFull) {
		po.logger.Error("канал переполнен", zap.String("Error", err.Error()), zap.String("orderID", orderID))
		http.Error(w, "Мы сохранили заказ, но не смогли добавить на обновление статуса. Повторите попытку позже.", http.StatusTeapot)
		return
	}

	if err != nil {
		po.logger.Error("добавить заказ не удалось", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if !my {
		po.logger.Error("заказ чужой", zap.String("orderID", orderID))
		http.Error(w, http.StatusText(http.StatusConflict), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if new {
		w.WriteHeader(http.StatusAccepted)
	} else {
		w.WriteHeader(http.StatusOK)
	}
}
