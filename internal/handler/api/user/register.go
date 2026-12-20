package handler_api_user

import (
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/form"
	serializer_api_user "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"go.uber.org/zap"
)

type AuthUserRegister interface {
	RegisterUser(login, password string) (*http.Cookie, error)
}

type RegisterSerializer interface {
	Serialize(w http.ResponseWriter, cookie *http.Cookie, err error)
}

type Register struct {
	authUser   AuthUserRegister
	serializer RegisterSerializer
	logger     *zap.Logger
}

func NewRegister(authUser AuthUserRegister, logger *zap.Logger) *Register {
	return &Register{authUser: authUser, serializer: serializer_api_user.NewRegisterSerializer(logger), logger: logger}
}

func (reg *Register) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	user, formErr := form.ValidateUser(w, r.Body)
	if formErr != nil {
		reg.logger.Error("Валидация не прошла", zap.String("Error", formErr.Text))
		http.Error(w, formErr.Text, formErr.Code)
		return
	}

	cookie, err := reg.authUser.RegisterUser(user.Login, user.Password)

	reg.serializer.Serialize(w, cookie, err)
}
