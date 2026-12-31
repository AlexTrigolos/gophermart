package serializerapiuser

import (
	"net/http"
)

type PostOrderSerializer struct {
}

func NewPostOrderSerializer() *PostOrderSerializer {
	return &PostOrderSerializer{}
}

func (s *PostOrderSerializer) Serialize(w http.ResponseWriter, new bool) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if new {
		w.WriteHeader(http.StatusAccepted)
	} else {
		w.WriteHeader(http.StatusOK)
	}
}
