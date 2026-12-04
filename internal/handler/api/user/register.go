package handler_api_user

import (
	"errors"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/form"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"go.uber.org/zap"
)

type AuthUserRegister interface {
	RegisterUser(login, password string) (*http.Cookie, error)
}

type Register struct {
	authUser AuthUserRegister
	logger   *zap.Logger
}

func NewRegister(authUser AuthUserRegister, logger *zap.Logger) *Register {
	return &Register{authUser: authUser, logger: logger}
}

func (reg *Register) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	user, formErr := form.ValidateUser(w, r.Body)
	if formErr != nil {
		reg.logger.Error("Валидация не прошла", zap.String("Error", formErr.Text))
		http.Error(w, formErr.Text, formErr.Code)
		return
	}

	cookie, err := reg.authUser.RegisterUser(user.Login, user.Password)
	if err != nil && !errors.Is(err, model.ErrConflictLogin) {
		reg.logger.Error("регистрация не удалась", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if errors.Is(err, model.ErrConflictLogin) {
		reg.logger.Error("при регистрации занят логин", zap.String("Error", err.Error()), zap.String("Login", user.Login))
		http.Error(w, http.StatusText(http.StatusConflict), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusOK)
}
