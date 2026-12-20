package serializer_api_user

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"go.uber.org/zap"
)

type BalanceSerializer struct {
	logger *zap.Logger
}

func NewBalanceSerializer(logger *zap.Logger) *BalanceSerializer {
	return &BalanceSerializer{logger: logger}
}

func (s *BalanceSerializer) Serialize(w http.ResponseWriter, balance *model.UserBalance, err error) {
	if err != nil {
		s.logger.Error("не удалось получить данные баланса", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// кодируем в буфер до записи заголовков: если кодировка упадёт, клиенту ещё можно отдать 500
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(balance); err != nil {
		s.logger.Error("не удалось закодировать ответ", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(buf.Bytes())
}
