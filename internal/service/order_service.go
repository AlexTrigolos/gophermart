package service

import (
	"context"
	"errors"
	"time"

	"github.com/AlexTrigolos/gophermart/internal/model"
)

type DataBaseOrder interface {
	AddOrder(ctx context.Context, userID, orderID string) (bool, bool, error)
	UserOrders(ctx context.Context, userID string) ([]model.UserOrder, error)
}

type StatusOrder interface {
	AddOrder(orderID string) error
}

type OrderService struct {
	db          DataBaseOrder
	statusOrder StatusOrder
}

func NewOrderService(db DataBaseOrder, statusOrder StatusOrder) *OrderService {
	return &OrderService{db: db, statusOrder: statusOrder}
}

func (os *OrderService) PostOrder(userID string, orderID string) (bool, bool, error) {
	valid, err := CheckLuna(orderID)
	if err != nil || !valid {
		return false, false, ErrNotValidOrderID
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	my, new, err := os.db.AddOrder(ctx, userID, orderID)
	if err != nil {
		return false, false, err
	}

	err = os.statusOrder.AddOrder(orderID)
	// ошибки очереди не фатальны: заказ уже в БД, при старте он будет загружен из неё
	if err != nil && !errors.Is(err, model.ErrDoneChannelClosed) && !errors.Is(err, model.ErrChannelFull) {
		return false, false, err
	}

	if errors.Is(err, model.ErrChannelFull) {
		return my, new, err
	}

	return my, new, nil
}

func (os *OrderService) GetOrders(userID string) ([]model.UserOrder, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return os.db.UserOrders(ctx, userID)
}
