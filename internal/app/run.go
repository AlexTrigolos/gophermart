package app

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	// регистрирует драйвер database/sql с именем "pgx", используемый в sql.Open
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/AlexTrigolos/gophermart/internal/client"
	"github.com/AlexTrigolos/gophermart/internal/config"
	migrateDB "github.com/AlexTrigolos/gophermart/internal/config/db"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/AlexTrigolos/gophermart/internal/router"
	"go.uber.org/zap"
)

// Сколько ждём завершения воркеров статусов заказов: клиентский запрос 30 сек,
// запрос к бд 3 сек, с запасом 60.
const workersShutdownTimeout = time.Minute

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

	// При ошибке миграции созданные ресурсы будут освобождены, после чего проверяем ошибку.
	defer func() {
		if dbDrv != nil {
			(*dbDrv).Close()
		}
		if m != nil {
			m.Close()
		}
	}()

	if err != nil {
		return logAndReturnError(logger, err)
	}

	accrualClient := client.NewAccrualClient(config.AccrualAddr, logger)

	doneCh := make(chan struct{})
	statusOrder, soFinishCh, err := model.NewStatusOrder(doneCh, db, accrualClient, logger)
	if err != nil {
		close(doneCh)

		return logAndReturnError(logger, err)
	}

	// Останавливаем воркеры до закрытия бд: при остановке они сбрасывают
	// накопленные статусы заказов, а запись идёт в открытое ещё соединение.
	defer func() {
		close(doneCh)

		select {
		case <-soFinishCh:
		case <-time.After(workersShutdownTimeout):
			logger.Warn("при завершении не дождались остановки воркеров статусов заказов")
		}
	}()

	r := router.NewRouter(db, statusOrder)

	rtr := r.GenerateRoutes(server)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err = server.ListenAndServe(config.Addr, rtr, ctx)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return logAndReturnError(logger, err)
	}

	logger.Info("сервер остановлен")
	return nil
}
