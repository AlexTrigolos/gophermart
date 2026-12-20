package serializer_api_user

import (
	"errors"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"go.uber.org/zap"
)

type WithdrawSerializer struct {
	logger *zap.Logger
}

func NewWithdrawSerializer(logger *zap.Logger) *WithdrawSerializer {
	return &WithdrawSerializer{logger: logger}
}

func (s *WithdrawSerializer) Serialize(w http.ResponseWriter, err error) {
	if errors.Is(err, service.ErrNotValidOrderID) {
		s.logger.Error("номер заказа не валидный", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusUnprocessableEntity), http.StatusUnprocessableEntity)
		return
	}

	if errors.Is(err, model.ErrInsufficientFunds) {
		s.logger.Error("недостаточно средств на счету", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusPaymentRequired), http.StatusPaymentRequired)
		return
	}

	if err != nil {
		s.logger.Error("списание не удалось", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}