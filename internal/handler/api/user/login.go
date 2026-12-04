package handler_api_user

import (
	"errors"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/form"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"go.uber.org/zap"
)

type AuthUserLogin interface {
	LoginUser(login, password string) (*http.Cookie, error)
}

type Login struct {
	authUser AuthUserLogin
	logger   *zap.Logger
}

func NewLogin(authUser AuthUserLogin, logger *zap.Logger) *Login {
	return &Login{authUser: authUser, logger: logger}
}

func (log *Login) LoginHandler(w http.ResponseWriter, r *http.Request) {
	user, formErr := form.ValidateUser(w, r.Body)
	if formErr != nil {
		log.logger.Error("Валидация не прошла", zap.String("Error", formErr.Text))
		http.Error(w, formErr.Text, formErr.Code)
		return
	}

	cookie, err := log.authUser.LoginUser(user.Login, user.Password)
	if err != nil && !errors.Is(err, model.ErrNoLoginUser) && !errors.Is(err, service.ErrNotValidPassword) {
		log.logger.Error("логин не удался", zap.String("Error", err.Error()))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	
	if errors.Is(err, model.ErrNoLoginUser) {
		log.logger.Error("при логине не нашли значение", zap.String("Error", err.Error()), zap.String("Login", user.Login))
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	} else if errors.Is(err, service.ErrNotValidPassword) {
		log.logger.Error("при логине не валидный пароль", zap.String("Error", err.Error()), zap.String("Password", user.Password))
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusOK)
}
