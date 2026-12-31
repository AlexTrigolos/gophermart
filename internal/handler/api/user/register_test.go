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
	"github.com/go-chi/chi/v5"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const rCookieValue = "dc2ee267-d789-48dd-a52d-243be81729bb.8806668b94a375c80a66b53bf72261f2f4a8cfc85792407e7386bba937c73dd0"

type MockAuthUserRegister struct{}

func (*MockAuthUserRegister) RegisterUser(ctx context.Context, login, password string) (*http.Cookie, error) {
	return &http.Cookie{
		Name:     string(auth.CookieName),
		Value:    rCookieValue,
		Path:     "/",
		MaxAge:   auth.CookieMaxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}, nil
}

type MockinvalidAuthUserRegister struct{}

func (*MockinvalidAuthUserRegister) RegisterUser(ctx context.Context, login, password string) (*http.Cookie, error) {
	return &http.Cookie{}, errors.New("ошибка регистрации")
}

type MockinvalidLoginAuthUserRegister struct{}

func (*MockinvalidLoginAuthUserRegister) RegisterUser(ctx context.Context, login, password string) (*http.Cookie, error) {
	return &http.Cookie{}, model.ErrConflictLogin
}

func TestNewRegister(t *testing.T) {
	logger := zap.NewNop()
	t.Run("создать новый Register", func(t *testing.T) {
		newRegister := NewRegister(&MockAuthUserRegister{}, logger)

		require.IsType(t, &Register{}, newRegister)
		assert.NotNil(t, newRegister.authUser)
		assert.NotNil(t, newRegister.serializer)
		assert.Equal(t, logger, newRegister.logger)
	})
}

func TestRegister_RegisterHandler(t *testing.T) {
	handler := chi.NewRouter()

	type want struct {
		statusCode  int
		contentType string
		response    string
	}
	tests := []struct {
		name     string
		body     string
		authUser AuthUserRegister
		want     want
	}{
		{
			name:     "удачная регистрация",
			body:     `{"login":"alex","password":"qwerty123"}`,
			authUser: &MockAuthUserRegister{},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "text/plain; charset=utf-8",
				response:    "",
			},
		},
		{
			name:     "не прошла форма",
			body:     `{"login":"","password":"qwerty123"}`,
			authUser: &MockAuthUserRegister{},
			want: want{
				statusCode:  http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
				response:    "переданный вами login пустой\n",
			},
		},
		{
			name:     "ошибка при регистрации",
			body:     `{"login":"alex","password":"qwerty123"}`,
			authUser: &MockinvalidAuthUserRegister{},
			want: want{
				statusCode:  http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				response:    "Internal Server Error\n",
			},
		},
		{
			name:     "при регистрации логин занят",
			body:     `{"login":"aleч","password":"qwerty123"}`,
			authUser: &MockinvalidLoginAuthUserRegister{},
			want: want{
				statusCode:  http.StatusConflict,
				contentType: "text/plain; charset=utf-8",
				response:    "Conflict\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			register := Register{authUser: tt.authUser, serializer: serializerapiuser.NewRegisterSerializer(), logger: zap.NewNop()}
			handler.Post("/api/user/register", register.RegisterHandler)
			srv := httptest.NewServer(handler)
			defer srv.Close()

			req := resty.New().R()
			req.Method = http.MethodPost
			req.URL = srv.URL + "/api/user/register"
			req.Body = tt.body

			resp, err := req.Send()
			require.NoError(t, err)

			assert.Equal(t, tt.want.statusCode, resp.StatusCode())
			assert.Equal(t, tt.want.contentType, resp.Header().Get("Content-Type"))

			assert.Equal(t, tt.want.response, string(resp.Body()))

			cookie := resp.Header().Get("Set-Cookie")

			if tt.want.statusCode == http.StatusOK {
				assert.Contains(t, cookie, "gophermart_cookie="+rCookieValue+"; Path=/; Max-Age="+strconv.Itoa(auth.CookieMaxAge)+"; HttpOnly; SameSite=Lax")
			} else {
				assert.Empty(t, cookie)
			}
		})
	}
}
