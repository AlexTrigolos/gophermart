package serializerapiuser

import (
	"net/http"
)

type LoginSerializer struct {}

func NewLoginSerializer() *LoginSerializer {
	return &LoginSerializer{}
}

func (s *LoginSerializer) Serialize(w http.ResponseWriter, cookie *http.Cookie) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusOK)
}
