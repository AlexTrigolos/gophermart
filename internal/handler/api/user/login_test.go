package handlerapiuser

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
	serializerapiuser "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const lCookieValue = "dc2ee267-d789-48dd-a52d-243be81729bb.8806668b94a375c80a66b53bf72261f2f4a8cfc85792407e7386bba937c73dd0"

type MockAuthUserLogin struct{}

func (*MockAuthUserLogin) LoginUser(ctx context.Context, login, password string) (*http.Cookie, error) {
	return &http.Cookie{
		Name:     string(auth.CookieName),
		Value:    lCookieValue,
		Path:     "/",
		MaxAge:   auth.CookieMaxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}, nil
}

type MockinvalidAuthUserLogin struct{}

func (*MockinvalidAuthUserLogin) LoginUser(ctx context.Context, login, password string) (*http.Cookie, error) {
	return &http.Cookie{}, errors.New("ошибка логина")
}

type MockinvalidLoginAuthUserLogin struct{}

func (*MockinvalidLoginAuthUserLogin) LoginUser(ctx context.Context, login, password string) (*http.Cookie, error) {
	return &http.Cookie{}, model.ErrNoLoginUser
}

type MockinvalidPasswordAuthUserLogin struct{}

func (*MockinvalidPasswordAuthUserLogin) LoginUser(ctx context.Context, login, password string) (*http.Cookie, error) {
	return &http.Cookie{}, service.ErrNotValidPassword
}

func TestNewLogin(t *testing.T) {
	logger := zap.NewNop()
	t.Run("создать новый Login", func(t *testing.T) {
		newLogin := NewLogin(&MockAuthUserLogin{}, logger)

		require.IsType(t, &Login{}, newLogin)
		assert.NotNil(t, newLogin.authUser)
		assert.NotNil(t, newLogin.serializer)
		assert.Equal(t, logger, newLogin.logger)
	})
}

func TestLogin_LoginHandler(t *testing.T) {
	handler := chi.NewRouter()

	type want struct {
		statusCode  int
		contentType string
		response    string
	}
	tests := []struct {
		name     string
		body     string
		authUser AuthUserLogin
		want     want
	}{
		{
			name:     "удачный логин",
			body:     `{"login":"alex","password":"qwerty123"}`,
			authUser: &MockAuthUserLogin{},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "text/plain; charset=utf-8",
				response:    "",
			},
		},
		{
			name:     "не прошла форма",
			body:     `{"login":"","password":"qwerty123"}`,
			authUser: &MockAuthUserLogin{},
			want: want{
				statusCode:  http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
				response:    "переданный вами login пустой\n",
			},
		},
		{
			name:     "ошибка при логине",
			body:     `{"login":"alex","password":"qwerty123"}`,
			authUser: &MockinvalidAuthUserLogin{},
			want: want{
				statusCode:  http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				response:    "Internal Server Error\n",
			},
		},
		{
			name:     "при логине логин не найден",
			body:     `{"login":"alex","password":"qwerty123"}`,
			authUser: &MockinvalidLoginAuthUserLogin{},
			want: want{
				statusCode:  http.StatusUnauthorized,
				contentType: "text/plain; charset=utf-8",
				response:    "Unauthorized\n",
			},
		},
		{
			name:     "при логине пароль не совпадает",
			body:     `{"login":"alex","password":"qwerty123"}`,
			authUser: &MockinvalidPasswordAuthUserLogin{},
			want: want{
				statusCode:  http.StatusUnauthorized,
				contentType: "text/plain; charset=utf-8",
				response:    "Unauthorized\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			login := Login{authUser: tt.authUser, serializer: serializerapiuser.NewLoginSerializer(), logger: zap.NewNop()}
			handler.Post("/api/user/login", login.LoginHandler)
			srv := httptest.NewServer(handler)
			defer srv.Close()

			req := resty.New().R()
			req.Method = http.MethodPost
			req.URL = srv.URL + "/api/user/login"
			req.Body = tt.body

			resp, err := req.Send()
			require.NoError(t, err)

			assert.Equal(t, tt.want.statusCode, resp.StatusCode())
			assert.Equal(t, tt.want.contentType, resp.Header().Get("Content-Type"))

			assert.Equal(t, tt.want.response, string(resp.Body()))

			cookie := resp.Header().Get("Set-Cookie")

			if tt.want.statusCode == http.StatusOK {
				assert.Contains(t, cookie, "gophermart_cookie="+lCookieValue+"; Path=/; Max-Age="+strconv.Itoa(auth.CookieMaxAge)+"; HttpOnly; SameSite=Lax")
			} else {
				assert.Empty(t, cookie)
			}
		})
	}
}
