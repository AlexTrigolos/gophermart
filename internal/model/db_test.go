package model

import (
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type MockMigration struct {
	execCount int
}

func (mm *MockMigration) RunMigrations(db *sql.DB) (*database.Driver, *migrate.Migrate, error) {
	mm.execCount++
	return nil, nil, nil
}

func TestNewDB(t *testing.T) {
	t.Run("удачное получение", func(t *testing.T) {
		database, _, err := sqlmock.New()
		require.NoError(t, err)
		defer database.Close()

		mockMigration := MockMigration{execCount: 0}

		db, _, _, err := NewDB(database, &mockMigration)
		require.NoError(t, err)
		assert.Equal(t, &DB{db: database}, db)
		assert.Equal(t, 1, mockMigration.execCount)
	})
}
