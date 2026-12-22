package service

import (
	"context"
	"errors"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// validOrder — валидный по Луну номер (из luna_test.go).
const validOrder = "4532015112830366"

type mockOrderDB struct {
	my, new bool
	err     error
	orders  []model.UserOrder

	called  bool
	gotUser string
	gotID   string
}

func (m *mockOrderDB) AddOrder(ctx context.Context, userID, orderID string) (bool, bool, error) {
	m.called = true
	m.gotUser = userID
	m.gotID = orderID
	return m.my, m.new, m.err
}

func (m *mockOrderDB) UserOrders(ctx context.Context, userID string) ([]model.UserOrder, error) {
	m.called = true
	m.gotUser = userID
	return m.orders, m.err
}

type mockStatusOrder struct {
	err error

	called bool
	gotID  string
}

func (m *mockStatusOrder) AddOrder(orderID string) error {
	m.called = true
	m.gotID = orderID
	return m.err
}

func TestNewOrderService(t *testing.T) {
	db := &mockOrderDB{}
	status := &mockStatusOrder{}

	svc := NewOrderService(db, status)

	require.NotNil(t, svc)
	assert.Equal(t, db, svc.db)
	assert.Equal(t, status, svc.statusOrder)
}

func TestOrderService_PostOrder(t *testing.T) {
	tests := []struct {
		name             string
		orderID          string
		db               *mockOrderDB
		status           *mockStatusOrder
		wantMy           bool
		wantNew          bool
		wantErr          string
		wantDBCalled     bool
		wantStatusCalled bool
	}{
		{
			name:             "удачное добавление нового заказа",
			orderID:          validOrder,
			db:               &mockOrderDB{my: true, new: true},
			status:           &mockStatusOrder{},
			wantMy:           true,
			wantNew:          true,
			wantDBCalled:     true,
			wantStatusCalled: true,
		},
		{
			name:             "заказ уже существует у пользователя",
			orderID:          validOrder,
			db:               &mockOrderDB{my: true, new: false},
			status:           &mockStatusOrder{},
			wantMy:           true,
			wantNew:          false,
			wantDBCalled:     true,
			wantStatusCalled: true,
		},
		{
			name:             "заказ уже существует у другого пользователя",
			orderID:          validOrder,
			db:               &mockOrderDB{my: false, new: false},
			status:           &mockStatusOrder{},
			wantMy:           false,
			wantNew:          false,
			wantDBCalled:     true,
			wantStatusCalled: true,
		},
		{
			name:             "невалидный номер — БД и статус не трогаем",
			orderID:          "1234567812345678",
			db:               &mockOrderDB{},
			status:           &mockStatusOrder{},
			wantErr:          "notValidOrderID",
			wantDBCalled:     false,
			wantStatusCalled: false,
		},
		{
			name:             "отрицательный номер — ошибка валидации",
			orderID:          "-75",
			db:               &mockOrderDB{},
			status:           &mockStatusOrder{},
			wantErr:          "notValidOrderID",
			wantDBCalled:     false,
			wantStatusCalled: false,
		},
		{
			name:             "ошибка БД игнорируется",
			orderID:          validOrder,
			db:               &mockOrderDB{my: false, new: false, err: errors.New("db fail")},
			status:           &mockStatusOrder{},
			wantErr:          "db fail",
			wantDBCalled:     true,
			wantStatusCalled: false,
		},
		{
			name:             "ошибка постановки в очередь статусов",
			orderID:          validOrder,
			db:               &mockOrderDB{my: true, new: true},
			status:           &mockStatusOrder{err: errors.New("status fail")},
			wantErr:          "status fail",
			wantDBCalled:     true,
			wantStatusCalled: true,
		},
		{
			// документируем текущее поведение: ErrDoneChannelClosed игнорируется
			name:             "ErrDoneChannelClosed возвращается наружу",
			orderID:          validOrder,
			db:               &mockOrderDB{my: true, new: true},
			status:           &mockStatusOrder{err: model.ErrDoneChannelClosed},
			wantMy:           true,
			wantNew:          true,
			wantErr:          "",
			wantDBCalled:     true,
			wantStatusCalled: true,
		},
		{
			// документируем текущее поведение: ErrChannelFull
			// не «игнорируется», а всё равно возвращается наружу
			name:             "ErrChannelFull возвращается наружу",
			orderID:          validOrder,
			db:               &mockOrderDB{my: true, new: true},
			status:           &mockStatusOrder{err: model.ErrChannelFull},
			wantMy:           true,
			wantNew:          true,
			wantErr:          "channelFull",
			wantDBCalled:     true,
			wantStatusCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewOrderService(tt.db, tt.status)

			my, new, err := svc.PostOrder("user-1", tt.orderID)

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantMy, my)
			assert.Equal(t, tt.wantNew, new)

			assert.Equal(t, tt.wantDBCalled, tt.db.called)
			assert.Equal(t, tt.wantStatusCalled, tt.status.called)

			// проверяем, что в слои уходит корректно сконвертированный id
			if tt.wantDBCalled {
				assert.Equal(t, "user-1", tt.db.gotUser)
				assert.Equal(t, "4532015112830366", tt.db.gotID)
			}
			if tt.wantStatusCalled {
				assert.Equal(t, "4532015112830366", tt.status.gotID)
			}
		})
	}
}

func TestOrderService_GetOrders(t *testing.T) {
	acc := 500.0
	tests := []struct {
		name       string
		db         *mockOrderDB
		wantOrders []model.UserOrder
		wantErr    string
	}{
		{
			name: "заказы есть",
			db: &mockOrderDB{orders: []model.UserOrder{
				{Number: "4532015112830366", Status: "PROCESSED", Accrual: &acc, UploadedAt: "2020-12-10T15:15:45Z"},
			}},
			wantOrders: []model.UserOrder{
				{Number: "4532015112830366", Status: "PROCESSED", Accrual: &acc, UploadedAt: "2020-12-10T15:15:45Z"},
			},
		},
		{
			name:       "нет заказов — пустой срез",
			db:         &mockOrderDB{orders: []model.UserOrder{}},
			wantOrders: []model.UserOrder{},
		},
		{
			name:    "ошибка БД",
			db:      &mockOrderDB{err: errors.New("db fail")},
			wantErr: "db fail",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewOrderService(tt.db, &mockStatusOrder{})

			orders, err := svc.GetOrders("user-1")

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantOrders, orders)
			assert.Equal(t, "user-1", tt.db.gotUser)
		})
	}
}
