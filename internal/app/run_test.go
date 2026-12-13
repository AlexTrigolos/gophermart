package app

import (
	"errors"
	"net/http"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type successes struct {
	listen int
	logger int
	gzip   int
	auth   int
}

func mockSuccessListenAndServe(successLAS *int) func(addr string, handler http.Handler) error {
	return func(addr string, handler http.Handler) error {
		*successLAS++
		return nil
	}
}

func mockLoggerMiddleware(successLogger *int) func(h http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		*successLogger++
		return h
	}
}

func mockGzipMiddleware(successGzip *int) func(h http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		*successGzip++
		return h
	}
}

func mockAuthMiddleware(successAuth *int) func(h http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		*successAuth++
		return h
	}
}

func mockPrepareServer(successes *successes, logger *zap.Logger, err error) func() (*config.Server, error) {
	return func() (*config.Server, error) {
		return &config.Server{
			ListenAndServe:   mockSuccessListenAndServe(&successes.listen),
			Config:           config.Config{DataBase: "postgres://gopher:gopherpassword@localhost:5432/gophermart?sslmode=disable"},
			Logger:           logger,
			LoggerMiddleware: mockLoggerMiddleware(&successes.logger),
			GzipMiddleware:   mockGzipMiddleware(&successes.gzip),
			AuthMiddleware:   mockAuthMiddleware(&successes.auth),
		}, err
	}
}

func mockApp(successes *successes, logger *zap.Logger, err error) *App {
	serverFunc := mockPrepareServer(successes, logger, err)
	return &App{prepareServer: serverFunc}
}

func TestNewApp(t *testing.T) {
	t.Run("создать новый App", func(t *testing.T) {
		newApp := NewApp()

		require.IsType(t, &App{prepareServer: config.PrepareServer}, newApp)
	})
}

func TestRunApp(t *testing.T) {
	tests := []struct {
		name       string
		logger     *zap.Logger
		serverErr  error
		errMessage string
	}{
		{
			name:       "удачный запуск",
			logger:     zap.NewNop(),
			serverErr:  nil,
			errMessage: "",
		},
		{
			name:       "ошибка подготовки сервера",
			logger:     zap.NewNop(),
			serverErr:  errors.New("что-то сломалось"),
			errMessage: "что-то сломалось",
		},
		{
			name:       "ошибка создания логера",
			logger:     nil,
			serverErr:  errors.New("не удалось создать логгер"),
			errMessage: "не удалось создать логгер",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			successes := successes{listen: 0, logger: 0, gzip: 0, auth: 0}
			app := mockApp(&successes, tt.logger, tt.serverErr)
			err := app.RunApp()
			if tt.errMessage == "" {
				require.NoError(t, err)
				assert.Equal(t, 1, successes.listen)
				assert.Greater(t, successes.logger, 0)
				assert.Greater(t, successes.gzip, 0)
				assert.Greater(t, successes.auth, 0)
			} else {
				require.ErrorContains(t, err, tt.errMessage)
				assert.Equal(t, 0, successes.listen)
				assert.Equal(t, 0, successes.logger)
				assert.Equal(t, 0, successes.gzip)
				assert.Equal(t, 0, successes.auth)
			}
		})
	}
}
