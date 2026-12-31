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

type AuthUserLogin interface {
	LoginUser(ctx context.Context, login, password string) (*http.Cookie, error)
}

type LoginSerializer interface {
	Serialize(w http.ResponseWriter, cookie *http.Cookie)
}

type Login struct {
	authUser   AuthUserLogin
	serializer LoginSerializer
	logger     *zap.Logger
}

func NewLogin(authUser AuthUserLogin, logger *zap.Logger) *Login {
	return &Login{authUser: authUser, serializer: serializerapiuser.NewLoginSerializer(), logger: logger}
}

func (log *Login) LoginHandler(w http.ResponseWriter, r *http.Request) {
	user, formErr := form.ValidateUser(w, r.Body)
	if formErr != nil {
		log.logger.Error("Валидация не прошла", zap.String("Error", formErr.Text))
		http.Error(w, formErr.Text, formErr.Code)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	cookie, err := log.authUser.LoginUser(ctx, user.Login, user.Password)
	if err != nil {
		handler.WriteError(w, log.logger, err)
		return
	}

	log.serializer.Serialize(w, cookie)
}
