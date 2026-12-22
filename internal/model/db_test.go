package model

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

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

func TestDB_AddOrder(t *testing.T) {
	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	db := &DB{db: database}

	tests := []struct {
		name              string
		userID            string
		orderID           string
		willSuccessReturn *sqlmock.Rows
		willFailReturn    error
		wantErr           string
		wantMy            bool
		wantNew           bool
	}{
		{
			name:              "удачное добавление заказа",
			userID:            "user_id",
			orderID:           "order_id",
			willSuccessReturn: sqlmock.NewRows([]string{"user_id", "isNew"}).AddRow("user_id", true),
			wantErr:           "",
			wantMy:            true,
			wantNew:           true,
		},
		{
			name:              "удачное получение заказа",
			userID:            "user_id",
			orderID:           "order_id",
			willSuccessReturn: sqlmock.NewRows([]string{"user_id", "isNew"}).AddRow("user_id", false),
			wantErr:           "",
			wantMy:            true,
			wantNew:           false,
		},
		{
			name:           "ошибка вставки",
			userID:         "user_id",
			orderID:        "order_id",
			willFailReturn: &pgconn.PgError{Code: pgerrcode.AdminShutdown, Message: "отключка"},
			wantErr:        ": отключка (SQLSTATE 57P01)",
			wantMy:         false,
			wantNew:        false,
		},
		{
			name:              "удачное определение чужлого заказа",
			userID:            "user_id",
			orderID:           "order_id",
			willSuccessReturn: sqlmock.NewRows([]string{"user_id", "isNew"}).AddRow("other_user_id", false),
			wantErr:           "",
			wantMy:            false,
			wantNew:           false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr == "" {
				mock.ExpectQuery(`INSERT INTO orders \(user_id, id\) VALUES \(\$1, \$2\) ON CONFLICT \(id\) DO UPDATE SET user_id = orders.user_id RETURNING user_id, \(uploaded_at = now\(\)\) AS is_new`).
					WithArgs(tt.userID, tt.orderID).
					WillReturnRows(tt.willSuccessReturn)
			} else {
				mock.ExpectQuery(`INSERT INTO orders \(user_id, id\) VALUES \(\$1, \$2\) ON CONFLICT \(id\) DO UPDATE SET user_id = orders.user_id RETURNING user_id, \(uploaded_at = now\(\)\) AS is_new`).
					WithArgs(tt.userID, tt.orderID).
					WillReturnError(tt.willFailReturn)
			}

			my, new, err := db.AddOrder(t.Context(), tt.userID, tt.orderID)
			if tt.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tt.wantErr)
			}
			assert.Equal(t, tt.wantMy, my)
			assert.Equal(t, tt.wantNew, new)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDB_UpdateStatus(t *testing.T) {
	// ожидаемый SQL для одного заказа
	const (
		sqlSingle = `WITH updated AS (UPDATE orders AS o SET status = v.status, accrual = v.accrual FROM (VALUES ($1, $2, $3::numeric)) AS v(id, status, accrual) WHERE o.id = v.id AND o.status <> 'PROCESSED' RETURNING o.user_id, o.status, o.accrual) UPDATE users AS u SET balance = u.balance + x.accrual FROM (SELECT user_id, SUM(accrual) AS accrual FROM updated WHERE status = 'PROCESSED' AND accrual IS NOT NULL GROUP BY user_id) AS x WHERE u.id = x.user_id`
		sqlTwo    = `WITH updated AS (UPDATE orders AS o SET status = v.status, accrual = v.accrual FROM (VALUES ($1, $2, $3::numeric), ($4, $5, $6::numeric)) AS v(id, status, accrual) WHERE o.id = v.id AND o.status <> 'PROCESSED' RETURNING o.user_id, o.status, o.accrual) UPDATE users AS u SET balance = u.balance + x.accrual FROM (SELECT user_id, SUM(accrual) AS accrual FROM updated WHERE status = 'PROCESSED' AND accrual IS NOT NULL GROUP BY user_id) AS x WHERE u.id = x.user_id`
	)

	ptr := func(v float64) *float64 { return &v }

	tests := []struct {
		name      string
		orders    []OrderStatusUpdate
		setupMock func(mock sqlmock.Sqlmock)
		wantErr   string
	}{
		{
			name:   "пустой список — нет обращений к БД",
			orders: nil,
			setupMock: func(mock sqlmock.Sqlmock) {
				// никаких Expect* — проверим ExpectationsWereMet ниже
			},
		},
		{
			name: "один заказ с accrual",
			orders: []OrderStatusUpdate{
				{ID: "order1", Status: "PROCESSED", Accrual: ptr(12.345)},
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(sqlSingle).
					WithArgs("order1", "PROCESSED", "12.35").
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			},
		},
		{
			name: "два заказа, accrual = nil",
			orders: []OrderStatusUpdate{
				{ID: "order1", Status: "INVALID", Accrual: nil},
				{ID: "order2", Status: "PROCESSED", Accrual: ptr(500)},
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(sqlTwo).
					WithArgs("order1", "INVALID", nil, "order2", "PROCESSED", "500.00").
					WillReturnResult(sqlmock.NewResult(0, 2))
				mock.ExpectCommit()
			},
		},
		{
			name: "ошибка BeginTx",
			orders: []OrderStatusUpdate{
				{ID: "order1", Status: "PROCESSED", Accrual: ptr(1)},
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin().WillReturnError(errors.New("begin fail"))
			},
			wantErr: "begin fail",
		},
		{
			name: "ошибка Exec (ожидается Rollback)",
			orders: []OrderStatusUpdate{
				{ID: "order1", Status: "PROCESSED", Accrual: ptr(1)},
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(sqlSingle).
					WithArgs("order1", "PROCESSED", "1.00").
					WillReturnError(errors.New("exec fail"))
				mock.ExpectRollback()
			},
			wantErr: "exec fail",
		},
		{
			name: "ошибка Commit",
			orders: []OrderStatusUpdate{
				{ID: "order1", Status: "PROCESSED", Accrual: ptr(1)},
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(sqlSingle).
					WithArgs("order1", "PROCESSED", "1.00").
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit().WillReturnError(errors.New("commit fail"))
			},
			wantErr: "commit fail",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)
			defer database.Close()

			db := &DB{db: database}
			tt.setupMock(mock)

			err = db.UpdateStatus(t.Context(), tt.orders)

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDB_numericArg(t *testing.T) {
	ptr := func(f float64) *float64 { return &f }

	tests := []struct {
		name string
		val  *float64
		want any
	}{
		{
			name: "nil возвращает nil (NULL)",
			val:  nil,
			want: nil,
		},
		{
			name: "целое значение",
			val:  ptr(10.0),
			want: "10.00",
		},
		{
			name: "округление до двух знаков",
			val:  ptr(12.345),
			want: "12.35", // FormatFloat округляет
		},
		{
			name: "значение с копейками",
			val:  ptr(99.9),
			want: "99.90",
		},
		{
			name: "ноль",
			val:  ptr(0.0),
			want: "0.00",
		},
		{
			name: "отрицательное значение",
			val:  ptr(-5.5),
			want: "-5.50",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, numericArg(tt.val))
		})
	}
}

func TestDB_Withdraw(t *testing.T) {
	const (
		updateSQL = `UPDATE users SET balance = balance - $2::numeric, withdrawn = withdrawn + $2::numeric WHERE id = $1 AND balance >= $2::numeric`
		insertSQL = `INSERT INTO withdrawals (user_id, order_id, sum) VALUES ($1, $2, $3::numeric)`
	)
	userID, orderID := "user-id", "2377225624"

	tests := []struct {
		name      string
		sum       float64
		setupMock func(mock sqlmock.Sqlmock)
		wantErr   string
	}{
		{
			name: "удачное списание",
			sum:  751,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(updateSQL).
					WithArgs(userID, "751.00").
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(insertSQL).
					WithArgs(userID, orderID, "751.00").
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
		},
		{
			name: "недостаточно средств — откат",
			sum:  751,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(updateSQL).
					WithArgs(userID, "751.00").
					WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectRollback()
			},
			wantErr: "insufficientFunds",
		},
		{
			name: "ошибка BeginTx",
			sum:  751,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin().WillReturnError(errors.New("begin fail"))
			},
			wantErr: "begin fail",
		},
		{
			name: "ошибка UPDATE",
			sum:  751,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(updateSQL).
					WithArgs(userID, "751.00").
					WillReturnError(errors.New("update fail"))
				mock.ExpectRollback()
			},
			wantErr: "update fail",
		},
		{
			name: "ошибка INSERT — откат",
			sum:  751,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(updateSQL).
					WithArgs(userID, "751.00").
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(insertSQL).
					WithArgs(userID, orderID, "751.00").
					WillReturnError(errors.New("insert fail"))
				mock.ExpectRollback()
			},
			wantErr: "insert fail",
		},
		{
			name: "ошибка Commit",
			sum:  751,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(updateSQL).
					WithArgs(userID, "751.00").
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(insertSQL).
					WithArgs(userID, orderID, "751.00").
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit().WillReturnError(errors.New("commit fail"))
			},
			wantErr: "commit fail",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)
			defer database.Close()

			tt.setupMock(mock)

			db := &DB{db: database}
			err = db.Withdraw(t.Context(), userID, orderID, tt.sum)

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDB_UserOrders(t *testing.T) {
	userID := "user-id"
	const query = `SELECT id, status, accrual, uploaded_at FROM orders WHERE user_id = \$1 ORDER BY uploaded_at DESC`

	ptr := func(v float64) *float64 { return &v }
	uploadedAt := time.Date(2020, 12, 10, 15, 15, 45, 0, time.UTC)

	tests := []struct {
		name    string
		rows    *sqlmock.Rows
		willErr error
		want    []UserOrder
		wantErr string
	}{
		{
			name: "заказы с начислением и без",
			rows: sqlmock.NewRows([]string{"id", "status", "accrual", "uploaded_at"}).
				AddRow("9278923470", "PROCESSED", "500.00", uploadedAt).
				AddRow("12345678903", "PROCESSING", nil, uploadedAt),
			want: []UserOrder{
				{Number: "9278923470", Status: "PROCESSED", Accrual: ptr(500), UploadedAt: "2020-12-10T15:15:45Z"},
				{Number: "12345678903", Status: "PROCESSING", Accrual: nil, UploadedAt: "2020-12-10T15:15:45Z"},
			},
		},
		{
			name: "нет заказов — пустой не-nil срез",
			rows: sqlmock.NewRows([]string{"id", "status", "accrual", "uploaded_at"}),
			want: []UserOrder{},
		},
		{
			name:    "ошибка выполнения запроса",
			willErr: errors.New("connection reset"),
			wantErr: "connection reset",
		},
		{
			name: "ошибка rows.Err",
			rows: sqlmock.NewRows([]string{"id", "status", "accrual", "uploaded_at"}).
				AddRow("9278923470", "PROCESSED", "500.00", uploadedAt).
				RowError(0, errors.New("iter fail")),
			wantErr: "iter fail",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			database, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer database.Close()

			if tt.willErr != nil {
				mock.ExpectQuery(query).WithArgs(userID).WillReturnError(tt.willErr)
			} else {
				mock.ExpectQuery(query).WithArgs(userID).WillReturnRows(tt.rows)
			}

			db := &DB{db: database}
			orders, err := db.UserOrders(t.Context(), userID)

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, orders)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDB_UserWithdrawals(t *testing.T) {
	userID := "user-id"
	const query = `SELECT order_id, sum, processed_at FROM withdrawals WHERE user_id = \$1 ORDER BY processed_at DESC`

	processedAt := time.Date(2020, 12, 9, 16, 9, 57, 0, time.UTC)

	tests := []struct {
		name    string
		rows    *sqlmock.Rows
		willErr error
		want    []UserWithdrawal
		wantErr string
	}{
		{
			name: "списания есть",
			rows: sqlmock.NewRows([]string{"order_id", "sum", "processed_at"}).
				AddRow("2377225624", "500.00", processedAt).
				AddRow("4532015112830366", "751.50", processedAt),
			want: []UserWithdrawal{
				{Order: "2377225624", Sum: 500, ProcessedAt: "2020-12-09T16:09:57Z"},
				{Order: "4532015112830366", Sum: 751.5, ProcessedAt: "2020-12-09T16:09:57Z"},
			},
		},
		{
			name: "списаний нет — пустой не-nil срез",
			rows: sqlmock.NewRows([]string{"order_id", "sum", "processed_at"}),
			want: []UserWithdrawal{},
		},
		{
			name:    "ошибка выполнения запроса",
			willErr: errors.New("connection reset"),
			wantErr: "connection reset",
		},
		{
			name: "ошибка rows.Err",
			rows: sqlmock.NewRows([]string{"order_id", "sum", "processed_at"}).
				AddRow("2377225624", "500.00", processedAt).
				RowError(0, errors.New("iter fail")),
			wantErr: "iter fail",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			database, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer database.Close()

			if tt.willErr != nil {
				mock.ExpectQuery(query).WithArgs(userID).WillReturnError(tt.willErr)
			} else {
				mock.ExpectQuery(query).WithArgs(userID).WillReturnRows(tt.rows)
			}

			db := &DB{db: database}
			withdrawals, err := db.UserWithdrawals(t.Context(), userID)

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, withdrawals)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDB_LoadOrdersStatusUpdate(t *testing.T) {
	const query = `SELECT id FROM orders WHERE status IN \('NEW', 'PROCESSING'\)`

	tests := []struct {
		name       string
		setupMock  func(mock sqlmock.Sqlmock)
		wantOrders []string
		wantErr    string
	}{
		{
			name: "удачное получение нескольких заказов",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).
						AddRow("order1").
						AddRow("order2"))
			},
			wantOrders: []string{"order1", "order2"},
		},
		{
			name: "пустой результат — пустой не-nil срез",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).
					WillReturnRows(sqlmock.NewRows([]string{"id"}))
			},
			wantOrders: []string{},
		},
		{
			name: "ошибка выполнения запроса",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).
					WillReturnError(errors.New("connection reset"))
			},
			wantErr: "connection reset",
		},
		{
			name: "ошибка rows.Err после итерации",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id"}).
					AddRow("order1").
					RowError(0, errors.New("iter fail"))
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			wantErr: "iter fail",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			database, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer database.Close()

			db := &DB{db: database}
			tt.setupMock(mock)

			orders, err := db.LoadOrdersStatusUpdate(t.Context())

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				assert.Nil(t, orders)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantOrders, orders)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
