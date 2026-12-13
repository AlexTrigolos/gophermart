package config

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/config/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const secretKey = "key"

func TestPrepareServer(t *testing.T) {
	t.Run("создали новый Server", func(t *testing.T) {
		t.Setenv("RUN_ADDRESS", ":8080")
		t.Setenv("ACCRUAL_SYSTEM_ADDRESS", "https://google.com")
		t.Setenv("DATABASE_URI", "database_uri")
		t.Setenv("SECRET_KEY", secretKey)

		preparedServer, err := PrepareServer()
		require.NoError(t, err)

		logger := zap.NewNop()
		signer := auth.NewSigner(secretKey)
		signedCookie := middleware.NewSignedCookie(signer, logger)

		expectedServer := &Server{
			ListenAndServe:   http.ListenAndServe,
			Config:           Config{Addr: ":8080", DataBase: "database_uri", SecretKey: secretKey, AccrualAddr: "https://google.com"},
			Logger:           logger,
			LoggerMiddleware: middleware.LoggerMiddleware(logger),
			GzipMiddleware:   middleware.GzipMiddleware,
			AuthMiddleware:   signedCookie.SignedCookieMiddleware,
			Signer:           signer,
		}

		require.IsType(t, expectedServer, preparedServer)

		assert.Equal(t, reflect.ValueOf(expectedServer.ListenAndServe), reflect.ValueOf(preparedServer.ListenAndServe))
		assert.Equal(t, expectedServer.Config, preparedServer.Config)
		assert.Equal(t, reflect.TypeOf(expectedServer.Logger), reflect.TypeOf(preparedServer.Logger))
		assert.Equal(t, reflect.TypeOf(expectedServer.LoggerMiddleware), reflect.TypeOf(preparedServer.LoggerMiddleware))
		assert.Equal(t, reflect.ValueOf(expectedServer.GzipMiddleware), reflect.ValueOf(preparedServer.GzipMiddleware))
		assert.Equal(t, reflect.TypeOf(expectedServer.AuthMiddleware), reflect.TypeOf(preparedServer.AuthMiddleware))
		assert.Equal(t, expectedServer.Signer, preparedServer.Signer)
	})
}
