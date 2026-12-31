package serializerapiuser

import (
	"bytes"
	"net/http"
)

type OrdersSerializer struct{}

func NewOrdersSerializer() *OrdersSerializer {
	return &OrdersSerializer{}
}

func (s *OrdersSerializer) Serialize(w http.ResponseWriter, buf bytes.Buffer) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(buf.Bytes())
}
