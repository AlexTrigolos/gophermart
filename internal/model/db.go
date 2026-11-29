package model

import (
	"database/sql"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
)

type DB struct {
	db *sql.DB
}

type MigrationService interface {
	RunMigrations(db *sql.DB) (*database.Driver, *migrate.Migrate, error)
}

func NewDB(database *sql.DB, migration MigrationService) (*DB, *database.Driver, *migrate.Migrate, error) {
	dbDrv, m, err := migration.RunMigrations(database)
	return &DB{db: database}, dbDrv, m, err
}
