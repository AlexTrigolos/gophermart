package config

import (
	"net/http"
	"os"
	"reflect"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/config/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestPrepareServer(t *testing.T) {
	os.Setenv("DATABASE_URI", "postgres://gopher:gopherpassword@localhost:5432/gophermart?sslmode=disable")
	defer func() { os.Unsetenv("DATABASE_URI") }()

	t.Run("создали новый Server", func(t *testing.T) {
		preparedServer, err := PrepareServer()
		require.NoError(t, err)

		logger := zap.NewNop()

		expectedServer := &Server{
			ListenAndServe:   http.ListenAndServe,
			Config:           Config{Addr: ":8080", DataBase: "postgres://gopher:gopherpassword@localhost:5432/gophermart?sslmode=disable"},
			Logger:           logger,
			LoggerMiddleware: middleware.LoggerMiddleware(logger),
			GzipMiddleware:   middleware.GzipMiddleware,
		}

		require.IsType(t, expectedServer, preparedServer)

		assert.Equal(t, reflect.ValueOf(expectedServer.ListenAndServe), reflect.ValueOf(preparedServer.ListenAndServe))
		assert.Equal(t, expectedServer.Config, preparedServer.Config)
		assert.Equal(t, reflect.TypeOf(expectedServer.Logger), reflect.TypeOf(preparedServer.Logger))
		assert.Equal(t, reflect.TypeOf(expectedServer.LoggerMiddleware), reflect.TypeOf(preparedServer.LoggerMiddleware))
		assert.Equal(t, reflect.ValueOf(expectedServer.GzipMiddleware), reflect.ValueOf(preparedServer.GzipMiddleware))
	})
}
