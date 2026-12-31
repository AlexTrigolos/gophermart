package service

import (
	"context"

	"github.com/AlexTrigolos/gophermart/internal/model"
)

type DataBaseBalance interface {
	UserBalance(ctx context.Context, userID string) (*model.UserBalance, error)
	Withdraw(ctx context.Context, userID, orderID string, sum float64) error
	UserWithdrawals(ctx context.Context, userID string) ([]model.UserWithdrawal, error)
}

type BalanceService struct {
	db DataBaseBalance
}

func NewBalanceService(db DataBaseBalance) *BalanceService {
	return &BalanceService{db: db}
}

func (bs *BalanceService) UserBalance(ctx context.Context, userID string) (*model.UserBalance, error) {
	return bs.db.UserBalance(ctx, userID)
}

func (bs *BalanceService) Withdraw(ctx context.Context, userID, orderID string, sum float64) error {
	valid, err := CheckLuna(orderID)
	if err != nil || !valid {
		return ErrNotValidOrderID
	}

	return bs.db.Withdraw(ctx, userID, orderID, sum)
}

func (bs *BalanceService) UserWithdrawals(ctx context.Context, userID string) ([]model.UserWithdrawal, error) {

	return bs.db.UserWithdrawals(ctx, userID)
}
