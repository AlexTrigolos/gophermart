package app

import (
	"database/sql"
	"log/slog"
	"os"
	"time"

	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"

	"github.com/AlexTrigolos/gophermart/internal/client"
	"github.com/AlexTrigolos/gophermart/internal/config"
	migrateDB "github.com/AlexTrigolos/gophermart/internal/config/db"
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

	if err != nil {
		return logAndReturnError(logger, err)
	}

	config := server.Config

	database, err := sql.Open("pgx", config.DataBase)
	if err != nil {
		return logAndReturnError(logger, err)
	}
	defer database.Close()

	db, dbDrv, m, err := model.NewDB(database, &migrateDB.MigrationService{})

	if err != nil {
		return logAndReturnError(logger, err)
	}

	defer func() {
		if dbDrv != nil {
			(*dbDrv).Close()
		}
		if m != nil {
			m.Close()
		}
	}()

	accrualClient := client.NewAccrualClient(config.AccrualAddr, logger)

	doneCh := make(chan struct{})
	statusOrder, soFinishCh, err := model.NewStatusOrder(doneCh, db, accrualClient, logger)
	if err != nil {
		close(doneCh)

		return logAndReturnError(logger, err)
	}

	defer func() {
		close(doneCh)

		select {
		case <-soFinishCh:
		case <-time.After(time.Minute): // клиентский запрос 30 сек, запрос к бд 3 сек, с запасом 60
			logger.Info("При завершении не дождались закрытия удалителя")
		}
	}()

	r := router.NewRouter(db, statusOrder)

	rtr := r.GenerateRoutes(server)

	err = server.ListenAndServe(config.Addr, rtr)
	if err != nil {
		return logAndReturnError(logger, err)
	}
	return nil
}
