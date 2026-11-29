package model

import (
	"database/sql"
)

type DB struct {
	db *sql.DB
}

func NewDB(database *sql.DB) *DB {
	return &DB{db: database}
}
