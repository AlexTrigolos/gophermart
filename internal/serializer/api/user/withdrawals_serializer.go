package serializer_api_user

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"go.uber.org/zap"
)

type WithdrawalsSerializer struct {
	logger *zap.Logger
}

func NewWithdrawalsSerializer(logger *zap.Logger) *WithdrawalsSerializer {
	return &WithdrawalsSerializer{logger: logger}
}

func (s *WithdrawalsSerializer) Serialize(w http.ResponseWriter, withdrawals []model.UserWithdrawal, err error) {
	if err != nil {
		s.logger.Error("не удалось получить список списаний", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// списаний нет — по спецификации отвечаем 204 без тела
	if len(withdrawals) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// кодируем в буфер до записи заголовков: если кодировка упадёт, клиенту ещё можно отдать 500
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(withdrawals); err != nil {
		s.logger.Error("не удалось закодировать ответ", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(buf.Bytes())
}