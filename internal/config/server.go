package config

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/config/middleware"
	"go.uber.org/zap"
)

// Таймауты http.Server: без них медленный клиент может удерживать соединение бесконечно.
const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 15 * time.Second
)

type Server struct {
	// ListenAndServe запускает сервер и блокируется до остановки.
	// ctx отменяется при получении сигнала ОС — по нему http.Server корректно завершает работу.
	ListenAndServe   func(addr string, handler http.Handler, ctx context.Context) error
	Config           Config
	Logger           *zap.Logger
	LoggerMiddleware func(http.Handler) http.Handler
	GzipMiddleware   func(http.Handler) http.Handler
	AuthMiddleware   func(http.Handler) http.Handler
	Signer           *auth.Signer
}

func PrepareServer() (*Server, error) {
	logger, err := zap.NewDevelopment()
	if err != nil {
		return &Server{}, err
	}

	config, err := ParseFlagsAndEnvs()
	if err != nil {
		return &Server{Logger: logger}, err
	}

	signer := auth.NewSigner(config.SecretKey)
	signedCookie := middleware.NewSignedCookie(signer, logger)

	server := &Server{
		ListenAndServe:   listenAndServe,
		Config:           config,
		Logger:           logger,
		LoggerMiddleware: middleware.LoggerMiddleware(logger),
		GzipMiddleware:   middleware.GzipMiddleware,
		AuthMiddleware:   signedCookie.SignedCookieMiddleware,
		Signer:           signer,
	}
	return server, nil
}

// listenAndServe создаёт http.Server и обслуживает запросы до отмены ctx.
// При отмене ctx сервер завершает активные запросы с таймаутом и закрывает слушатель,
// поэтому defer-и вызывающей стороны (остановка воркеров, закрытие БД) выполняются на живой БД.
func listenAndServe(addr string, handler http.Handler, ctx context.Context) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	// После успешного Shutdown ListenAndServe завершается с http.ErrServerClosed:
	// для вызывающей стороны это штатная остановка, а не ошибка.
	<-serverErr
	return nil
}
