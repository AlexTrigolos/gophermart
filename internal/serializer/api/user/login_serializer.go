package serializer_api_user

import (
	"errors"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"go.uber.org/zap"
)

type LoginSerializer struct {
	logger *zap.Logger
}

func NewLoginSerializer(logger *zap.Logger) *LoginSerializer {
	return &LoginSerializer{logger: logger}
}

func (s *LoginSerializer) Serialize(w http.ResponseWriter, cookie *http.Cookie, err error) {
	if err != nil && !errors.Is(err, model.ErrNoLoginUser) && !errors.Is(err, service.ErrNotValidPassword) {
		s.logger.Error("логин не удался", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if errors.Is(err, model.ErrNoLoginUser) {
		s.logger.Error("при логине не нашли значение", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	if errors.Is(err, service.ErrNotValidPassword) {
		s.logger.Error("при логине не валидный пароль", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusOK)
}