package serializerapiuser

import (
	"net/http"
)

type WithdrawSerializer struct {
}

func NewWithdrawSerializer() *WithdrawSerializer {
	return &WithdrawSerializer{}
}

func (s *WithdrawSerializer) Serialize(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
}
