package handler_api_user

import (
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/form"
	serializer_api_user "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"go.uber.org/zap"
)

type PostOrderService interface {
	PostOrder(userID string, orderID string) (bool, bool, error)
}

type PostOrderSerializer interface {
	Serialize(w http.ResponseWriter, my, new bool, err error)
}

type PostOrder struct {
	logger       *zap.Logger
	orderService PostOrderService
	serializer   PostOrderSerializer
}

func NewPostOrder(orderService PostOrderService, logger *zap.Logger) *PostOrder {
	return &PostOrder{orderService: orderService, serializer: serializer_api_user.NewPostOrderSerializer(logger), logger: logger}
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

	po.serializer.Serialize(w, my, new, err)
}
