package serializerapiuser

import (
	"bytes"
	"net/http"
)

type BalanceSerializer struct{}

func NewBalanceSerializer() *BalanceSerializer {
	return &BalanceSerializer{}
}

func (s *BalanceSerializer) Serialize(w http.ResponseWriter, buf bytes.Buffer) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(buf.Bytes())
}
