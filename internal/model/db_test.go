package model

import (
	"testing"

	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDB(t *testing.T) {
	t.Run("удачное получение", func(t *testing.T) {
		database, _, err := sqlmock.New()
		require.NoError(t, err)
		defer database.Close()

		db := NewDB(database)
		assert.Equal(t, &DB{db: database}, db)
	})
}
