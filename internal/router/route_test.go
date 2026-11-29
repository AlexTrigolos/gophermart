package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/config"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type MockedDB struct{}

func TestNewRouter(t *testing.T) {
	t.Run("создать новый Router", func(t *testing.T) {
		database, _, err := sqlmock.New()
		require.NoError(t, err)
		defer database.Close()

		db := model.NewDB(database)
		newRouter := NewRouter(db)

		require.IsType(t, &Router{db: database}, newRouter)
	})
}

func TestGenerateRoutes(t *testing.T) {
	os.Setenv("DATABASE_URI", "postgres://gopher:gopherpassword@localhost:5432/gophermart?sslmode=disable")
	defer func() { os.Unsetenv("DATABASE_URI") }()

	t.Run("удачный сгенерировали роуты", func(t *testing.T) {
		gr := NewRouter(&MockedDB{})
		server, err := config.PrepareServer()
		require.NoError(t, err)
		router := gr.GenerateRoutes(server)

		require.NoError(t, err)

		srv := httptest.NewServer(router)
		defer srv.Close()

		// Get("/", handler.StatusHandler)
		req := resty.New().R()
		requests := [1][2]string{
			{http.MethodGet, ""},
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
