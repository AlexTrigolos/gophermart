package service

import (
	"context"
	"time"

	"github.com/AlexTrigolos/gophermart/internal/model"
)

type DataBaseBalance interface {
	UserBalance(ctx context.Context, userID string) (*model.UserBalance, error)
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
