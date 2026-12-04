package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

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

func TestNewRouter(t *testing.T) {
	t.Run("создать новый Router", func(t *testing.T) {
		newRouter := NewRouter(&MockedDB{})
		require.IsType(t, &Router{db: &MockedDB{}}, newRouter)
	})
}

func TestGenerateRoutes(t *testing.T) {
	t.Run("удачный сгенерировали роуты", func(t *testing.T) {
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
}
