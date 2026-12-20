package serializer_api_user

import (
	"errors"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"go.uber.org/zap"
)

type PostOrderSerializer struct {
	logger *zap.Logger
}

func NewPostOrderSerializer(logger *zap.Logger) *PostOrderSerializer {
	return &PostOrderSerializer{logger: logger}
}

func (s *PostOrderSerializer) Serialize(w http.ResponseWriter, my, new bool, err error) {
	if errors.Is(err, service.ErrNotValidOrderID) {
		s.logger.Error("номер заказа не валидный", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusUnprocessableEntity), http.StatusUnprocessableEntity)
		return
	}

	if errors.Is(err, model.ErrChannelFull) {
		s.logger.Error("канал переполнен", zap.String("Error", err.Error()))
		http.Error(w, "Мы сохранили заказ, но не смогли добавить на обновление статуса. Повторите попытку позже.", http.StatusTeapot)
		return
	}

	if err != nil {
		s.logger.Error("добавить заказ не удалось", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if !my {
		s.logger.Error("заказ чужой")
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
