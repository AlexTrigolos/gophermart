package config

import (
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/config/middleware"
	"go.uber.org/zap"
)

type Server struct {
	ListenAndServe         func(addr string, handler http.Handler) error
	Config                 Config
	Logger                 *zap.Logger
	LoggerMiddleware       func(http.Handler) http.Handler
	GzipMiddleware         func(http.Handler) http.Handler
	SignedCookieMiddleware func(http.Handler) http.Handler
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

	signedCookie := middleware.NewSignedCookie(auth.NewSigner(config.SecretKey), logger)

	server := &Server{
		ListenAndServe:         http.ListenAndServe,
		Config:                 config,
		Logger:                 logger,
		LoggerMiddleware:       middleware.LoggerMiddleware(logger),
		GzipMiddleware:         middleware.GzipMiddleware,
		SignedCookieMiddleware: signedCookie.SignedCookieMiddleware,
	}
	return server, nil
}
