package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
)

// testDSN — строка подключения к тестовой БД; по умолчанию локальная gophermart.
const testDSN = "postgres://gopher:gopherpassword@localhost:5432/gophermart?sslmode=disable"

// dbAvailable проверяет доступность БД с коротким таймаутом: без этого
// go test ./... на машине без PostgreSQL падал бы вместо пропуска.
func dbAvailable(t *testing.T) bool {
	t.Helper()

	database, err := sql.Open("pgx", testDSN)
	if err != nil {
		return false
	}
	defer database.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return database.PingContext(ctx) == nil
}

func TestMigrationService_RunMigrations(t *testing.T) {
	if !dbAvailable(t) {
		t.Skip("PostgreSQL недоступен: интеграционный тест пропущен")
	}

	t.Run("удачно мигрирует", func(t *testing.T) {
		database, err := sql.Open("pgx", testDSN)
		require.NoError(t, err)
		defer database.Close()

		var ms MigrationService
		_, _, err = ms.RunMigrations(database)
		require.NoError(t, err)
	})
}
