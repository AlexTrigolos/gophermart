package serializer_api_user

import (
	"errors"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"go.uber.org/zap"
)

type RegisterSerializer struct {
	logger *zap.Logger
}

func NewRegisterSerializer(logger *zap.Logger) *RegisterSerializer {
	return &RegisterSerializer{logger: logger}
}

func (s *RegisterSerializer) Serialize(w http.ResponseWriter, cookie *http.Cookie, err error) {
	if err != nil && !errors.Is(err, model.ErrConflictLogin) {
		s.logger.Error("регистрация не удалась", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if errors.Is(err, model.ErrConflictLogin) {
		s.logger.Error("при регистрации занят логин", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusConflict), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusOK)
}