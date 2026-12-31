package handlerapiuser

import (
	"context"
	"net/http"
	"time"

	"github.com/AlexTrigolos/gophermart/internal/form"
	"github.com/AlexTrigolos/gophermart/internal/handler"
	serializerapiuser "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"go.uber.org/zap"
)

type AuthUserRegister interface {
	RegisterUser(ctx context.Context, login, password string) (*http.Cookie, error)
}

type RegisterSerializer interface {
	Serialize(w http.ResponseWriter, cookie *http.Cookie)
}

type Register struct {
	authUser   AuthUserRegister
	serializer RegisterSerializer
	logger     *zap.Logger
}

func NewRegister(authUser AuthUserRegister, logger *zap.Logger) *Register {
	return &Register{authUser: authUser, serializer: serializerapiuser.NewRegisterSerializer(), logger: logger}
}

func (reg *Register) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	user, formErr := form.ValidateUser(w, r.Body)
	if formErr != nil {
		reg.logger.Error("Валидация не прошла", zap.String("Error", formErr.Text))
		http.Error(w, formErr.Text, formErr.Code)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	cookie, err := reg.authUser.RegisterUser(ctx, user.Login, user.Password)
	if err != nil {
		handler.WriteError(w, reg.logger, err)
		return
	}

	reg.serializer.Serialize(w, cookie)
}
