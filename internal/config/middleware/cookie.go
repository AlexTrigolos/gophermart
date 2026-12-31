package middleware

import (
	"context"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"go.uber.org/zap"
)

const AuthKeyName = "gophermart_auth"

type SignedCookie struct {
	signer *auth.Signer
	logger *zap.Logger
}

func NewSignedCookie(signer *auth.Signer, logger *zap.Logger) *SignedCookie {
	return &SignedCookie{signer: signer, logger: logger}
}

func (sc SignedCookie) SignedCookieMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var id string
		var ok bool

		cookie, err := r.Cookie(string(auth.CookieName))
		if err == nil {
			id, ok = sc.signer.Verify(cookie.Value)
			if ok {
				sc.logger.Info("кука пользователя", zap.String("id", id))
			} else {
				sc.logger.Info("кука пользователя не прошла проверку подлинности")
				http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
				return
			}
		} else {
			sc.logger.Info("нет куки")
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			return
		}

		h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), AuthKeyName, id)))
	})
}

func GetUser(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(AuthKeyName).(string)
	return id, ok
}
