package config

import (
	"context"
	"net"
	"net/http"
	"reflect"
	"testing"
	"time"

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
			ListenAndServe:   listenAndServe,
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

func TestListenAndServe(t *testing.T) {
	t.Run("завершает активные запросы и освобождает слушатель по отмене контекста", func(t *testing.T) {
		requestHandled := make(chan struct{})
		handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			close(requestHandled)
			w.WriteHeader(http.StatusOK)
		})

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		// Порт 0 — ОС сама выбирает свободный адрес, тесты не конфликтуют между собой.
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		addr := listener.Addr().String()
		require.NoError(t, listener.Close())

		done := make(chan error, 1)
		go func() {
			done <- listenAndServe(addr, handler, ctx)
		}()

		// Ждём, пока сервер встанет на слушатель, иначе запрос уйдёт в пустой порт.
		require.Eventually(t, func() bool {
			conn, dialErr := net.DialTimeout("tcp", addr, time.Second)
			if dialErr != nil {
				return false
			}
			return conn.Close() == nil
		}, 5*time.Second, 20*time.Millisecond, "сервер не начал принимать соединения")

		resp, err := http.Get("http://" + addr)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.NoError(t, resp.Body.Close())

		<-requestHandled

		cancel()

		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(shutdownTimeout):
			require.Fail(t, "сервер не остановился по отмене контекста")
		}

		// Слушатель закрыт: новое подключение к тому же адресу невозможно.
		_, err = net.DialTimeout("tcp", addr, time.Second)
		require.Error(t, err)
	})

	t.Run("ошибка запуска сервера возвращается вызывающей стороне", func(t *testing.T) {
		// Занятый порт: Bind до освобождения не удаётся, ListenAndServe завершается ошибкой.
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		err = listenAndServe(listener.Addr().String(), http.NewServeMux(), ctx)
		require.Error(t, err)
		require.NotErrorIs(t, err, context.Canceled)

		require.NoError(t, listener.Close())
	})
}
