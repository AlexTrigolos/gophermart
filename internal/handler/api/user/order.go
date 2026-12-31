package handlerapiuser

import (
	"context"
	"net/http"
	"time"

	"github.com/AlexTrigolos/gophermart/internal/config/middleware"
	"github.com/AlexTrigolos/gophermart/internal/form"
	"github.com/AlexTrigolos/gophermart/internal/handler"
	"github.com/AlexTrigolos/gophermart/internal/model"
	serializerapiuser "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"go.uber.org/zap"
)

type PostOrderService interface {
	PostOrder(ctx context.Context, userID string, orderID string) (bool, bool, error)
}

type PostOrderSerializer interface {
	Serialize(w http.ResponseWriter, new bool)
}

type PostOrder struct {
	logger       *zap.Logger
	orderService PostOrderService
	serializer   PostOrderSerializer
}

func NewPostOrder(orderService PostOrderService, logger *zap.Logger) *PostOrder {
	return &PostOrder{orderService: orderService, serializer: serializerapiuser.NewPostOrderSerializer(), logger: logger}
}

func (po *PostOrder) PostOrderHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUser(r.Context())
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

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	my, new, err := po.orderService.PostOrder(ctx, userID, orderID)
	if err != nil {
		handler.WriteError(w, po.logger, err)
		return
	}

	if !my {
		handler.WriteError(w, po.logger, model.ErrConflictOrder)
		return
	}

	po.serializer.Serialize(w, new)
}
