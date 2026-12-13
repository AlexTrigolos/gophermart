package service

import (
	"context"
	"errors"
	"strconv"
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

func (os *OrderService) PostOrder(userID string, orderID int) (bool, bool, error) {
	valid, err := CheckLuna(orderID)
	if err != nil || !valid {
		return false, false, ErrNotValidOrderID
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	id := strconv.Itoa(orderID)
	my, new, err := os.db.AddOrder(ctx, userID, id)
	if err != nil {
		return false, false, err
	}

	err = os.statusOrder.AddOrder(id)
	// игнорируем ошибку завершения сервися, если появится, потому что в бд сохранили, а при старте мы и так будем запрашивать обновления статусов
	if err != nil && !errors.Is(err, model.ErrDoneChannelClosed) {
		return false, false, err
	}

	return my, new, nil
}

func (os *OrderService) GetOrders(userID string) ([]model.UserOrder, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return os.db.UserOrders(ctx, userID)
}
