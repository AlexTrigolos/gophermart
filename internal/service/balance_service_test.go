package service

import (
	"context"
	"errors"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockBalanceDB struct {
	balance   *model.UserBalance
	balanceEr error

	withdrawErr error

	withdrawals   []model.UserWithdrawal
	withdrawalsEr error

	called  bool
	gotUser string
	gotID   string
	gotSum  float64
}

func (m *mockBalanceDB) UserBalance(ctx context.Context, userID string) (*model.UserBalance, error) {
	m.called = true
	m.gotUser = userID
	return m.balance, m.balanceEr
}

func (m *mockBalanceDB) Withdraw(ctx context.Context, userID, orderID string, sum float64) error {
	m.called = true
	m.gotUser = userID
	m.gotID = orderID
	m.gotSum = sum
	return m.withdrawErr
}

func (m *mockBalanceDB) UserWithdrawals(ctx context.Context, userID string) ([]model.UserWithdrawal, error) {
	m.called = true
	m.gotUser = userID
	return m.withdrawals, m.withdrawalsEr
}

func TestNewBalanceService(t *testing.T) {
	db := &mockBalanceDB{}

	svc := NewBalanceService(db)

	require.NotNil(t, svc)
	assert.Equal(t, db, svc.db)
}

func TestBalanceService_UserBalance(t *testing.T) {
	tests := []struct {
		name     string
		db       *mockBalanceDB
		want     *model.UserBalance
		wantErr  string
		wantCall bool
	}{
		{
			name:     "удачное получение",
			db:       &mockBalanceDB{balance: &model.UserBalance{Balance: 100, Withdrawn: 50}},
			want:     &model.UserBalance{Balance: 100, Withdrawn: 50},
			wantCall: true,
		},
		{
			name:     "ошибка БД",
			db:       &mockBalanceDB{balanceEr: errors.New("db fail")},
			wantErr:  "db fail",
			wantCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewBalanceService(tt.db)

			got, err := svc.UserBalance(t.Context(), "user-1")

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
			assert.Equal(t, tt.wantCall, tt.db.called)
			assert.Equal(t, "user-1", tt.db.gotUser)
		})
	}
}

func TestBalanceService_Withdraw(t *testing.T) {
	tests := []struct {
		name         string
		orderID      string
		sum          float64
		db           *mockBalanceDB
		wantErr      string
		wantDBCalled bool
	}{
		{
			name:         "удачное списание",
			orderID:      "4532015112830366",
			sum:          751,
			db:           &mockBalanceDB{},
			wantDBCalled: true,
		},
		{
			name:         "номер не число — 422, БД не трогаем",
			orderID:      "abc",
			sum:          751,
			db:           &mockBalanceDB{},
			wantErr:      "notValidOrderID",
			wantDBCalled: false,
		},
		{
			name:         "номер не проходит Луна — 422",
			orderID:      "1234567812345678",
			sum:          751,
			db:           &mockBalanceDB{},
			wantErr:      "notValidOrderID",
			wantDBCalled: false,
		},
		{
			name:         "недостаточно средств",
			orderID:      "4532015112830366",
			sum:          751,
			db:           &mockBalanceDB{withdrawErr: model.ErrInsufficientFunds},
			wantErr:      "insufficientFunds",
			wantDBCalled: true,
		},
		{
			name:         "ошибка БД",
			orderID:      "4532015112830366",
			sum:          751,
			db:           &mockBalanceDB{withdrawErr: errors.New("db fail")},
			wantErr:      "db fail",
			wantDBCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewBalanceService(tt.db)

			err := svc.Withdraw(t.Context(), "user-1", tt.orderID, tt.sum)

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantDBCalled, tt.db.called)
			if tt.wantDBCalled {
				assert.Equal(t, "user-1", tt.db.gotUser)
				assert.Equal(t, tt.orderID, tt.db.gotID)
				assert.Equal(t, tt.sum, tt.db.gotSum)
			}
		})
	}
}

func TestBalanceService_UserWithdrawals(t *testing.T) {
	tests := []struct {
		name string
		db   *mockBalanceDB
		want []model.UserWithdrawal
		err  string
	}{
		{
			name: "списания есть",
			db: &mockBalanceDB{withdrawals: []model.UserWithdrawal{
				{Order: "2377225624", Sum: 751, ProcessedAt: "2020-12-09T16:09:57Z"},
			}},
			want: []model.UserWithdrawal{
				{Order: "2377225624", Sum: 751, ProcessedAt: "2020-12-09T16:09:57Z"},
			},
		},
		{
			name: "списаний нет — пустой срез",
			db:   &mockBalanceDB{withdrawals: []model.UserWithdrawal{}},
			want: []model.UserWithdrawal{},
		},
		{
			name: "ошибка БД",
			db:   &mockBalanceDB{withdrawalsEr: errors.New("db fail")},
			err:  "db fail",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewBalanceService(tt.db)

			got, err := svc.UserWithdrawals(t.Context(), "user-1")

			if tt.err != "" {
				require.ErrorContains(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, "user-1", tt.db.gotUser)
		})
	}
}
