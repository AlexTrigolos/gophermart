package model

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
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

func TestDB_Register(t *testing.T) {
	id, login, password := "1", "user", "hash"

	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	db := &DB{db: database}

	tests := []struct {
		name              string
		willSuccessReturn driver.Result
		willFailReturn    error
		wantErr           string
	}{
		{
			name:              "удачная регистрация",
			willSuccessReturn: sqlmock.NewResult(1, 1),
			wantErr:           "",
		},
		{
			name:           "ошибка вставки",
			willFailReturn: &pgconn.PgError{Code: pgerrcode.AdminShutdown, Message: "отключка"},
			wantErr:        ": отключка (SQLSTATE 57P01)",
		},
		{
			name:           "ошибка вставки (дубликат)",
			willFailReturn: &pgconn.PgError{Code: pgerrcode.UniqueViolation, Message: "уникальности ошибку ты получил"},
			wantErr:        "уникальности ошибку ты получил",
		},
		{
			name:           "ошибка вставки (дубликат логина)",
			willFailReturn: &pgconn.PgError{Code: pgerrcode.UniqueViolation, Message: "уникальности ошибку ты получил", ConstraintName: "users_login_uniq"},
			wantErr:        "conflictLogin",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr == "" {
				mock.ExpectExec(`INSERT INTO users \(id, login, password\) VALUES \(\$1, \$2, \$3\)`).
					WithArgs(id, login, password).
					WillReturnResult(tt.willSuccessReturn)
			} else {
				mock.ExpectExec(`INSERT INTO users \(id, login, password\) VALUES \(\$1, \$2, \$3\)`).
					WithArgs(id, login, password).
					WillReturnError(tt.willFailReturn)
			}

			err = db.Register(t.Context(), id, login, password)
			if tt.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tt.wantErr)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDB_Login(t *testing.T) {
	login := "user"

	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	db := &DB{db: database}

	tests := []struct {
		name              string
		willSuccessReturn *sqlmock.Rows
		willFailReturn    error
		wantErr           string
	}{
		{
			name:              "удачный логин",
			willSuccessReturn: sqlmock.NewRows([]string{"id", "login", "password"}).AddRow("1", "user", "hash"),
			wantErr:           "",
		},
		{
			name:           "нет логина",
			willFailReturn: sql.ErrNoRows,
			wantErr:        "noLoginUser",
		},
		{
			name:           "ошибка базы",
			willFailReturn: errors.New("connection reset"),
			wantErr:        "connection reset",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr == "" {
				mock.ExpectQuery(`SELECT id, login, password FROM users WHERE login = \$1`).
					WithArgs("user").
					WillReturnRows(tt.willSuccessReturn)
			} else {
				mock.ExpectQuery(`SELECT id, login, password FROM users WHERE login = \$1`).
					WithArgs("user").
					WillReturnError(tt.willFailReturn)
			}

			user, err := db.Login(t.Context(), login)
			if tt.wantErr == "" {
				require.NoError(t, err)
				assert.Equal(t, &DBUser{ID: "1", Login: "user", Password: "hash"}, user)
			} else {
				require.ErrorContains(t, err, tt.wantErr)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDB_UserBalance(t *testing.T) {
	userID := "userID"

	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	db := &DB{db: database}

	tests := []struct {
		name              string
		willSuccessReturn *sqlmock.Rows
		willFailReturn    error
		err               string
	}{
		{
			name:              "удачное получение баланса",
			willSuccessReturn: sqlmock.NewRows([]string{"balance", "withdrawn"}).AddRow("3681.381", "3871293.4234"),
			err:               "",
		},
		{
			name:              "баланса не число",
			willSuccessReturn: sqlmock.NewRows([]string{"balance", "withdrawn"}).AddRow("ваваыва", "3871293.4234"),
			err:               "strconv.ParseFloat: parsing \"ваваыва\": invalid syntax",
		},
		{
			name:              "трата баллов не число",
			willSuccessReturn: sqlmock.NewRows([]string{"balance", "withdrawn"}).AddRow("3681.381", "ваваыва"),
			err:               "strconv.ParseFloat: parsing \"ваваыва\": invalid syntax",
		},
		{
			name:           "ошибка базы",
			willFailReturn: errors.New("connection reset"),
			err:            "connection reset",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.willSuccessReturn != nil {
				mock.ExpectQuery(`SELECT balance, withdrawn FROM users WHERE id = \$1`).
					WithArgs(userID).
					WillReturnRows(tt.willSuccessReturn)
			} else {
				mock.ExpectQuery(`SELECT balance, withdrawn FROM users WHERE id = \$1`).
					WithArgs(userID).
					WillReturnError(tt.willFailReturn)
			}
			balance, err := db.UserBalance(t.Context(), userID)
			if tt.err == "" {
				require.NoError(t, err)
				assert.Equal(t, &UserBalance{Balance: 3681.381, Withdrawn: 3871293.4234}, balance)
			} else {
				require.ErrorContains(t, err, tt.err)
				assert.Equal(t, &UserBalance{}, balance)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
