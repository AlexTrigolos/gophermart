package model

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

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

func (db *DB) Register(ctx context.Context, id, login, hashedPassword string) error {
	_, err := db.db.ExecContext(
		ctx,
		`INSERT INTO users (id, login, password) VALUES ($1, $2, $3)`,
		id,
		login,
		hashedPassword,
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

func (db *DB) AddOrder(ctx context.Context, userID, orderID string) (bool, bool, error) {
	var existingUserID string
	var xmax uint32
	err := db.db.QueryRowContext(
		ctx,
		`INSERT INTO orders (user_id, id) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET user_id = orders.user_id RETURNING user_id, xmax`,
		userID,
		orderID,
	).Scan(&existingUserID, &xmax)

	if err != nil {
		return false, false, err
	}

	return existingUserID == userID, xmax == 0, nil
}

func (db *DB) UpdateStatus(ctx context.Context, orders []OrderStatusUpdate) error {
	if len(orders) == 0 {
		return nil
	}

	tx, err := db.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// на случай паники/раннего возврата — откат, если коммит не выполнен
	defer tx.Rollback()

	// Один UPDATE на батч через VALUES: быстрее, чем N отдельных запросов.
	// CTE возвращает только реально обновлённые заказы, чтобы начислить баллы
	// ровно один раз — при первом переходе заказа в PROCESSED.
	var sb strings.Builder
	sb.WriteString(`WITH updated AS (UPDATE orders AS o SET status = v.status, accrual = v.accrual FROM (VALUES `)

	args := make([]any, 0, len(orders)*3)
	for i, u := range orders {
		if i > 0 {
			sb.WriteString(", ")
		}
		base := i * 3
		// accrual кастим к NUMERIC, т.к. в VALUES он приходит как text
		sb.WriteString("($")
		sb.WriteString(strconv.Itoa(base + 1))
		sb.WriteString(", $")
		sb.WriteString(strconv.Itoa(base + 2))
		sb.WriteString(", $")
		sb.WriteString(strconv.Itoa(base + 3))
		sb.WriteString("::numeric)")

		args = append(args, u.ID, u.Status, numericArg(u.Accrual))
	}
	sb.WriteString(`) AS v(id, status, accrual) WHERE o.id = v.id AND o.status <> 'PROCESSED' RETURNING o.user_id, o.status, o.accrual) `)
	sb.WriteString(`UPDATE users AS u SET balance = u.balance + x.accrual FROM (SELECT user_id, SUM(accrual) AS accrual FROM updated WHERE status = 'PROCESSED' AND accrual IS NOT NULL GROUP BY user_id) AS x WHERE u.id = x.user_id`)

	_, err = tx.ExecContext(ctx, sb.String(), args...)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// numericArg готовит аргумент для NUMERIC: nil → NULL, иначе строка с двумя знаками.
func numericArg(v *float64) any {
	if v == nil {
		return nil
	}
	return strconv.FormatFloat(*v, 'f', 2, 64)
}

// Withdraw списывает баллы в счёт оплаты заказа. Баланс и факт списания
// меняются в одной транзакции, иначе счёт может разойтись с withdrawals.
func (db *DB) Withdraw(ctx context.Context, userID, orderID string, sum float64) error {
	// NUMERIC в БД передаём строкой — float8 драйвер не приведёт к numeric сам
	sumArg := numericArg(&sum)

	tx, err := db.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// на случай паники/раннего возврата — откат, если коммит не выполнен
	defer tx.Rollback()

	// условие balance >= $2 делает списание атомарным: параллельные запросы не уведут счёт в минус
	res, err := tx.ExecContext(
		ctx,
		`UPDATE users SET balance = balance - $2::numeric, withdrawn = withdrawn + $2::numeric WHERE id = $1 AND balance >= $2::numeric`,
		userID,
		sumArg,
	)
	if err != nil {
		return err
	}

	updated, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if updated == 0 {
		return ErrInsufficientFunds
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO withdrawals (user_id, order_id, sum) VALUES ($1, $2, $3::numeric)`,
		userID,
		orderID,
		sumArg,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (db *DB) UserOrders(ctx context.Context, userID string) ([]UserOrder, error) {
	rows, err := db.db.QueryContext(
		ctx,
		`SELECT id, status, accrual, uploaded_at FROM orders WHERE user_id = $1 ORDER BY uploaded_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// пустой результат отдаём не-nil срезом, чтобы handler различил «нет заказов» (204)
	orders := make([]UserOrder, 0)
	for rows.Next() {
		var o UserOrder
		var accrual sql.NullString
		var uploadedAt time.Time
		if err := rows.Scan(&o.Number, &o.Status, &accrual, &uploadedAt); err != nil {
			return nil, err
		}
		o.UploadedAt = uploadedAt.Format(time.RFC3339)
		if accrual.Valid {
			v, err := strconv.ParseFloat(accrual.String, 64)
			if err != nil {
				return nil, err
			}
			o.Accrual = &v
		}
		orders = append(orders, o)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return orders, nil
}

func (db *DB) UserWithdrawals(ctx context.Context, userID string) ([]UserWithdrawal, error) {
	rows, err := db.db.QueryContext(
		ctx,
		`SELECT order_id, sum, processed_at FROM withdrawals WHERE user_id = $1 ORDER BY processed_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// пустой результат отдаём не-nil срезом, чтобы handler различил «нет списаний» (204)
	withdrawals := make([]UserWithdrawal, 0)
	for rows.Next() {
		var w UserWithdrawal
		var sum string
		var processedAt time.Time
		if err := rows.Scan(&w.Order, &sum, &processedAt); err != nil {
			return nil, err
		}
		w.ProcessedAt = processedAt.Format(time.RFC3339)

		v, err := strconv.ParseFloat(sum, 64)
		if err != nil {
			return nil, err
		}
		w.Sum = v

		withdrawals = append(withdrawals, w)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return withdrawals, nil
}

func (db *DB) LoadOrdersStatusUpdate(ctx context.Context) ([]string, error) {
	rows, err := db.db.QueryContext(ctx, `SELECT id FROM orders WHERE status IN ('NEW', 'PROCESSING')`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []string{}
	for rows.Next() {
		var order string
		if err := rows.Scan(&order); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return orders, nil
}
