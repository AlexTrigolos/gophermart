package serializerapiuser

import (
	"bytes"
	"net/http"
)

type WithdrawalsSerializer struct{}

func NewWithdrawalsSerializer() *WithdrawalsSerializer {
	return &WithdrawalsSerializer{}
}

func (s *WithdrawalsSerializer) Serialize(w http.ResponseWriter, buf bytes.Buffer) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(buf.Bytes())
}
