package model

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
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

func (db *DB) Register(ctx context.Context, id, login, hashed_password string) error {
	_, err := db.db.ExecContext(
		ctx,
		`INSERT INTO users (id, login, password) VALUES ($1, $2, $3)`,
		id,
		login,
		hashed_password,
	)

	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	if pgErr.Code == pgerrcode.UniqueViolation && pgErr.ConstraintName == "users_login_uniq" {
		return ErrConflictLogin
	}

	return err
}

func (db *DB) Login(ctx context.Context, login string) (*DBUser, error) {
	var u DBUser
	err := db.db.QueryRowContext(
		ctx,
		`SELECT id, login, password FROM users WHERE login = $1`,
		login,
	).Scan(&u.ID, &u.Login, &u.Password)

	if err == nil {
		return &u, nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoLoginUser
	}

	return nil, err
}

func (db *DB) UserBalance(ctx context.Context, userID string) (*UserBalance, error) {
	balance, witdrawn := "", ""
	err := db.db.QueryRowContext(ctx, `SELECT balance, withdrawn FROM users WHERE id = $1`, userID).Scan(&balance, &witdrawn)
	if err != nil {
		return &UserBalance{}, err
	}

	bal, err := strconv.ParseFloat(balance, 64)
	if err != nil {
		return &UserBalance{}, err
	}

	wit, err := strconv.ParseFloat(witdrawn, 64)
	if err != nil {
		return &UserBalance{}, err
	}

	return &UserBalance{Balance: bal, Withdrawn: wit}, err
}
