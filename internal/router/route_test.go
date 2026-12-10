package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/config"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type MockedDB struct{}

func (*MockedDB) Register(ctx context.Context, id, login, hashed_password string) error {
	return nil
}
func (*MockedDB) Login(ctx context.Context, login string) (*model.DBUser, error) {
	return &model.DBUser{ID: "1", Login: "l", Password: "p"}, nil
}
func (*MockedDB) UserBalance(ctx context.Context, userID string) (*model.UserBalance, error) {
	return &model.UserBalance{Balance: 1, Withdrawn: 1}, nil
}

func TestNewRouter(t *testing.T) {
	t.Run("создать новый Router", func(t *testing.T) {
		newRouter := NewRouter(&MockedDB{})
		require.IsType(t, &Router{db: &MockedDB{}}, newRouter)
	})
}

func TestGenerateRoutes(t *testing.T) {
	t.Run("удачно сгенерировали роуты", func(t *testing.T) {
		t.Setenv("DATABASE_URI", "database_uri")
		t.Setenv("SECRET_KEY", "secretKey")

		gr := NewRouter(&MockedDB{})
		server, err := config.PrepareServer()
		require.NoError(t, err)
		router := gr.GenerateRoutes(server)

		require.NoError(t, err)

		srv := httptest.NewServer(router)
		defer srv.Close()

		// Get("/", handler.StatusHandler)
		// Post("/api/user/register", handler_api_user.RegisterHandler)
		// Post("/api/user/login", handler_api_user.LoginHandler)
		req := resty.New().R()
		requests := [3][2]string{
			{http.MethodGet, ""},
			{http.MethodPost, "/api/user/register"},
			{http.MethodPost, "/api/user/login"},
		}
		for _, request := range requests {
			req.Method = request[0]
			req.URL = srv.URL + request[1]

			resp, err := req.Send()
			require.NoError(t, err)

			assert.NotEqual(t, http.StatusNotFound, resp.StatusCode(), "http страница не найдена")
			assert.NotEqual(t, http.StatusInternalServerError, resp.StatusCode(), "ошибка выполнения")
		}
	})

	t.Run("удачно сгенерировали роуты с авторизацией", func(t *testing.T) {
		secretKey := "secretKey"
		t.Setenv("DATABASE_URI", "database_uri")
		t.Setenv("SECRET_KEY", secretKey)

		gr := NewRouter(&MockedDB{})
		server, err := config.PrepareServer()
		require.NoError(t, err)
		router := gr.GenerateRoutes(server)

		srv := httptest.NewServer(router)
		defer srv.Close()

		validCookie := &http.Cookie{
			Name:     string(auth.CookieName),
			Value:    auth.NewSigner(secretKey).Sign("abc"),
			Path:     "/",
			MaxAge:   auth.CookieMaxAge,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Secure:   true,
		}

		requests := []struct {
			name     string
			method   string
			path     string
			cookie   *http.Cookie
			wantCode int
		}{
			{
				name:     "удачный вход с валидной кукой",
				method:   http.MethodGet,
				path:     "/api/user/balance",
				cookie:   validCookie,
				wantCode: http.StatusOK,
			},
			{
				name:     "без куки — 401",
				method:   http.MethodGet,
				path:     "/api/user/balance",
				cookie:   nil,
				wantCode: http.StatusUnauthorized,
			},
		}

		for _, reqCase := range requests {
			t.Run(reqCase.name, func(t *testing.T) {
				req := resty.New().R()
				req.Method = reqCase.method
				req.URL = srv.URL + reqCase.path

				if reqCase.cookie != nil {
					req.SetCookie(reqCase.cookie)
				}

				resp, err := req.Send()
				require.NoError(t, err)

				assert.Equal(t, reqCase.wantCode, resp.StatusCode())
			})
		}
	})
}
