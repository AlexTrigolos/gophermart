package database

import (
	"database/sql"
	"testing"

	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/stretchr/testify/require"
)

func TestMigrationService_RunMigrations(t *testing.T) {
	t.Run("удачно мигрирует", func(t *testing.T) {
		database, err := sql.Open("pgx", "postgres://gopher:gopherpassword@localhost:5432/gophermart?sslmode=disable")
		require.NoError(t, err)
		defer database.Close()

		var ms MigrationService
		_, _, err = ms.RunMigrations(database)
		require.NoError(t, err)
	})
}
