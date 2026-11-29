package config

import (
	"net/http"

	"go.uber.org/zap"
)

type Server struct {
	ListenAndServe func(addr string, handler http.Handler) error
	Config         Config
	Logger         *zap.Logger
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

	server := &Server{
		ListenAndServe: http.ListenAndServe,
		Config:         config,
		Logger:         logger,
	}
	return server, nil
}
