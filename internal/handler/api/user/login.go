package handler_api_user

import (
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/form"
	serializer_api_user "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"go.uber.org/zap"
)

type AuthUserLogin interface {
	LoginUser(login, password string) (*http.Cookie, error)
}

type LoginSerializer interface {
	Serialize(w http.ResponseWriter, cookie *http.Cookie, err error)
}

type Login struct {
	authUser   AuthUserLogin
	serializer LoginSerializer
	logger     *zap.Logger
}

func NewLogin(authUser AuthUserLogin, logger *zap.Logger) *Login {
	return &Login{authUser: authUser, serializer: serializer_api_user.NewLoginSerializer(logger), logger: logger}
}

func (log *Login) LoginHandler(w http.ResponseWriter, r *http.Request) {
	user, formErr := form.ValidateUser(w, r.Body)
	if formErr != nil {
		log.logger.Error("Валидация не прошла", zap.String("Error", formErr.Text))
		http.Error(w, formErr.Text, formErr.Code)
		return
	}

	cookie, err := log.authUser.LoginUser(user.Login, user.Password)

	log.serializer.Serialize(w, cookie, err)
}
