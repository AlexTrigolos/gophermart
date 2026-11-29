package app

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"

	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"

	"github.com/AlexTrigolos/gophermart/internal/config"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/AlexTrigolos/gophermart/internal/router"
	"go.uber.org/zap"
)

func logAndReturnError(logger *zap.Logger, err error) error {
	logger.Error("запуск сервера", zap.String("Error", err.Error()))
	return err
}

func invalidLogger(logger *zap.Logger, err error) bool {
	if logger != nil {
		return false
	}

	lg := slog.New(slog.NewTextHandler(os.Stdout, nil))
	lg.Error("не удалось создать zap логер", "error", err)
	return true
}

type App struct {
	prepareServer func() (*config.Server, error)
}

func NewApp() *App {
	return &App{prepareServer: config.PrepareServer}
}

func (a App) RunApp() error {
	server, err := a.prepareServer()

	logger := server.Logger
	if invalidLogger(logger, err) {
		return err
	}
	defer logger.Sync()

	Url := "aa"
	fmt.Println(Url)
	if err != nil {
		return logAndReturnError(logger, err)
	}

	config := server.Config

	database, err := sql.Open("pgx", config.DataBase)
	fmt.Println(database)
	if err != nil {
		return logAndReturnError(logger, err)
	}
	defer database.Close()

	db := model.NewDB(database)

	r := router.NewRouter(db)

	rtr := r.GenerateRoutes(server)

	err = server.ListenAndServe(config.Addr, rtr)
	if err != nil {
		return logAndReturnError(logger, err)
	}
	return nil
}
