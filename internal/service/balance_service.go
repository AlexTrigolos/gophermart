package service

import (
	"context"
	"strconv"
	"time"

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

func (bs *BalanceService) UserBalance(userID string) (*model.UserBalance, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return bs.db.UserBalance(ctx, userID)
}

func (bs *BalanceService) Withdraw(userID, orderID string, sum float64) error {
	order, err := strconv.Atoi(orderID)
	if err != nil {
		return ErrNotValidOrderID
	}

	valid, err := CheckLuna(order)
	if err != nil || !valid {
		return ErrNotValidOrderID
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return bs.db.Withdraw(ctx, userID, orderID, sum)
}

func (bs *BalanceService) UserWithdrawals(userID string) ([]model.UserWithdrawal, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return bs.db.UserWithdrawals(ctx, userID)
}
