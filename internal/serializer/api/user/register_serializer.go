package serializerapiuser

import (
	"net/http"
)

type RegisterSerializer struct{}

func NewRegisterSerializer() *RegisterSerializer {
	return &RegisterSerializer{}
}

func (s *RegisterSerializer) Serialize(w http.ResponseWriter, cookie *http.Cookie) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusOK)
}
