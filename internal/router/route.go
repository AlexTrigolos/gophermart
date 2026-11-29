package router

import (
	"github.com/AlexTrigolos/gophermart/internal/config"
	"github.com/AlexTrigolos/gophermart/internal/handler"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type DataBase interface{}

type Router struct {
	db DataBase
}

func NewRouter(db DataBase) *Router {
	return &Router{db: db}
}

func (gr *Router) GenerateRoutes(server *config.Server) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.ClientIPFromRemoteAddr, middleware.Recoverer, server.LoggerMiddleware, server.GzipMiddleware)

	r.Get("/", handler.StatusHandler)

	return r
}
