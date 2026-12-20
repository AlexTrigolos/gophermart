package model

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/AlexTrigolos/gophermart/internal/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// ---------- моки ----------

type mockUpdateLoadStatus struct {
	mu sync.Mutex

	updateStatusErr error
	loadOrdersRes   []string
	loadOrdersErr   error

	updateStatusCalls [][]OrderStatusUpdate
}

func (m *mockUpdateLoadStatus) UpdateStatus(_ context.Context, orders []OrderStatusUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.updateStatusCalls = append(m.updateStatusCalls, orders)
	return m.updateStatusErr
}

func (m *mockUpdateLoadStatus) LoadOrdersStatusUpdate(_ context.Context) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loadOrdersRes, m.loadOrdersErr
}

func (m *mockUpdateLoadStatus) totalUpdates() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, batch := range m.updateStatusCalls {
		n += len(batch)
	}
	return n
}

type mockGetOrderStatus struct {
	mu sync.Mutex

	order *client.AccrualOrder
	err   error
	calls int
}

func (m *mockGetOrderStatus) GetOrderStatus(_ string) (*client.AccrualOrder, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls++
	return m.order, m.err
}

func newTestSO(db UpdateLoadStatusOrder, accr GetOrderStatus, buf int) *StatusOrder {
	return &StatusOrder{
		db:      db,
		accrual: accr,
		logger:  zap.NewNop(),
		doneCh:  make(chan struct{}),
		updChan: make(chan string, buf),
	}
}

// ---------- NewStatusOrder ----------

func TestNewStatusOrder(t *testing.T) {
	t.Run("успех", func(t *testing.T) {
		db := &mockUpdateLoadStatus{loadOrdersRes: []string{"o1"}}
		accr := &mockGetOrderStatus{order: &client.AccrualOrder{Status: client.StatusProcessed}}

		so, finishCh, err := NewStatusOrder(make(chan struct{}), db, accr, zap.NewNop())

		require.NoError(t, err)
		require.NotNil(t, so)
		assert.NotNil(t, finishCh)

		time.Sleep(50 * time.Millisecond)
		close(so.doneCh)

		select {
		case <-finishCh:
		case <-time.After(2 * time.Second):
			t.Fatal("finishChan не закрылся")
		}
	})

	t.Run("ошибка loadOrders — finishChan закрыт", func(t *testing.T) {
		db := &mockUpdateLoadStatus{loadOrdersErr: errors.New("db fail")}

		_, finishCh, err := NewStatusOrder(make(chan struct{}), db, &mockGetOrderStatus{}, zap.NewNop())

		require.Error(t, err)
		select {
		case <-finishCh:
		default:
			t.Fatal("finishChan должен быть закрыт при ошибке")
		}
	})
}

// ---------- AddOrder ----------

func TestStatusOrder_AddOrder(t *testing.T) {
	t.Run("успех — заказ в канал", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)

		err := so.AddOrder("order1")

		require.NoError(t, err)
		assert.Equal(t, "order1", <-so.updChan)
	})

	t.Run("doneCh закрыт — ErrDoneChannelClosed", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)
		close(so.doneCh)

		err := so.AddOrder("order1")

		require.ErrorIs(t, err, ErrDoneChannelClosed)
	})

	t.Run("канал полон — ErrChannelFull", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 1)
		so.updChan <- "existing"

		err := so.AddOrder("order1")

		require.ErrorIs(t, err, ErrChannelFull)
	})
}

// ---------- addOrders ----------

func TestStatusOrder_addOrders(t *testing.T) {
	t.Run("заполняет канал", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)

		so.addOrders([]string{"o1", "o2", "o3"})

		assert.Equal(t, "o1", <-so.updChan)
		assert.Equal(t, "o2", <-so.updChan)
		assert.Equal(t, "o3", <-so.updChan)
	})

	for i := 0; i < 10; i++ {
		t.Run("прерывается при закрытом doneCh", func(t *testing.T) {
			so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 2)
			close(so.doneCh)

			so.addOrders([]string{"o1", "o2", "o3"})

			assert.Empty(t, so.updChan)
		})
	}
}

// ---------- runWorkers (интеграционный) ----------

func TestStatusOrder_runWorkers(t *testing.T) {
	db := &mockUpdateLoadStatus{}
	// все заказы сразу PROCESSED — processOrder вернёт 0 и не зациклится
	accr := &mockGetOrderStatus{order: &client.AccrualOrder{Status: client.StatusProcessed}}

	so := newTestSO(db, accr, 10)
	finishCh := make(chan struct{})

	go so.runWorkers(finishCh)

	require.NoError(t, so.AddOrder("order1"))

	time.Sleep(100 * time.Millisecond)
	close(so.doneCh)

	select {
	case <-finishCh:
	case <-time.After(3 * time.Second):
		t.Fatal("воркеры не завершились")
	}

	assert.Greater(t, db.totalUpdates(), 0, "UpdateStatus должен вызваться при остановке")
}

// ---------- processOrder ----------

func TestStatusOrder_processOrder(t *testing.T) {
	tests := []struct {
		name       string
		order      *client.AccrualOrder
		accrErr    error
		wantDelay  time.Duration
		wantInChan bool
		wantBufLen int
		wantStatus string
	}{
		{
			name:       "PROCESSED — завершён, не возвращается в очередь",
			order:      &client.AccrualOrder{Status: client.StatusProcessed, Accrual: ptrF(100)},
			wantDelay:  0,
			wantInChan: false,
			wantBufLen: 1,
			wantStatus: string(client.StatusProcessed),
		},
		{
			name:       "INVALID — неудачной, возвращается в очередь",
			order:      &client.AccrualOrder{Status: client.StatusInvalid},
			wantDelay:  0,
			wantInChan: false,
			wantBufLen: 1,
			wantStatus: string(client.StatusInvalid),
		},
		{
			name:       "REGISTERED — маппится в NEW, возвращается в очередь",
			order:      &client.AccrualOrder{Status: client.StatusRegistered},
			wantDelay:  0,
			wantInChan: true,
			wantBufLen: 1,
			wantStatus: newStatus,
		},
		{
			name:       "PROCESSING — возвращается в очередь",
			order:      &client.AccrualOrder{Status: client.StatusProcessing},
			wantDelay:  0,
			wantInChan: true,
			wantBufLen: 1,
			wantStatus: string(client.StatusProcessing),
		},
		{
			name:       "429 — возвращает RetryAfter, заказ в очереди",
			accrErr:    &client.TooManyRequestsError{RetryAfter: 30 * time.Second},
			wantDelay:  30 * time.Second,
			wantInChan: true,
			wantBufLen: 0,
		},
		{
			name:       "500 — возвращает 2s, заказ в очереди",
			accrErr:    client.ErrClientInternalServerError,
			wantDelay:  2 * time.Second,
			wantInChan: true,
			wantBufLen: 0,
		},
		{
			name:       "204 — возвращает 0, заказ в очереди",
			accrErr:    client.ErrClientNoContent,
			wantDelay:  0,
			wantInChan: true,
			wantBufLen: 0,
		},
		{
			name:       "прочая ошибка — возвращает 0, заказ в очереди",
			accrErr:    errors.New("network"),
			wantDelay:  0,
			wantInChan: true,
			wantBufLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accr := &mockGetOrderStatus{order: tt.order, err: tt.accrErr}
			so := newTestSO(&mockUpdateLoadStatus{}, accr, 10)

			delay := so.processOrder("order1")

			assert.Equal(t, tt.wantDelay, delay)
			assert.Equal(t, tt.wantBufLen, len(so.updateOrders))
			if tt.wantBufLen > 0 {
				assert.Equal(t, tt.wantStatus, so.updateOrders[0].Status)
			} else {
				assert.Empty(t, so.updateOrders)
			}

			if tt.wantInChan {
				assert.Equal(t, "order1", <-so.updChan)
			} else {
				assert.Empty(t, so.updChan)
			}
		})
	}

	t.Run("канал полон при ошибке — warn, не паникует", func(t *testing.T) {
		accr := &mockGetOrderStatus{err: errors.New("fail")}
		so := newTestSO(&mockUpdateLoadStatus{}, accr, 1)
		so.updChan <- "blocker"

		delay := so.processOrder("order1")

		assert.Equal(t, time.Duration(0), delay)
		assert.Equal(t, "blocker", <-so.updChan)
	})
}

// ---------- persistStatus ----------

func TestStatusOrder_persistStatus(t *testing.T) {
	tests := []struct {
		name       string
		status     client.AccrualStatus
		wantFinish bool
		wantStatus string
	}{
		{
			name:       "REGISTERED → NEW",
			status:     client.StatusRegistered,
			wantFinish: false,
			wantStatus: newStatus,
		},
		{
			name:       "PROCESSING → PROCESSING",
			status:     client.StatusProcessing,
			wantFinish: false,
			wantStatus: string(client.StatusProcessing),
		},
		{
			name:       "PROCESSED → PROCESSED",
			status:     client.StatusProcessed,
			wantFinish: true,
			wantStatus: string(client.StatusProcessed),
		},
		{
			name:       "INVALID → INVALID",
			status:     client.StatusInvalid,
			wantFinish: true,
			wantStatus: string(client.StatusInvalid),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)
			order := &client.AccrualOrder{Status: tt.status, Accrual: ptrF(42.5)}

			finish := so.persistStatus("order1", order)

			assert.Equal(t, tt.wantFinish, finish)
			require.Len(t, so.updateOrders, 1)
			assert.Equal(t, tt.wantStatus, so.updateOrders[0].Status)
			assert.Equal(t, "order1", so.updateOrders[0].ID)
			require.NotNil(t, so.updateOrders[0].Accrual)
			assert.Equal(t, 42.5, *so.updateOrders[0].Accrual)
		})
	}
}

// ---------- updateDB ----------

func TestStatusOrder_updateDB(t *testing.T) {
	// t.Run("меньше 1000 без принуждения — не вызывает БД", func(t *testing.T) {
	// 	db := &mockUpdateLoadStatus{}
	// 	so := newTestSO(db, &mockGetOrderStatus{}, 10)
	// 	so.updateOrders = make([]OrderStatusUpdate, 999)

	// 	so.updateDB(false)

	// 	assert.Empty(t, db.updateStatusCalls)
	// })

	t.Run("1000+ без принуждения — вызывает БД и очищает буфер", func(t *testing.T) {
		db := &mockUpdateLoadStatus{}
		so := newTestSO(db, &mockGetOrderStatus{}, 10)
		so.updateOrders = make([]OrderStatusUpdate, 1000)

		so.updateDB(false)

		assert.Len(t, db.updateStatusCalls, 1)
		assert.Len(t, db.updateStatusCalls[0], 1000)
		assert.Empty(t, so.updateOrders)
	})

	t.Run("пустой буфер при принуждении — не вызывает БД", func(t *testing.T) {
		db := &mockUpdateLoadStatus{}
		so := newTestSO(db, &mockGetOrderStatus{}, 10)

		so.updateDB(true)

		assert.Empty(t, db.updateStatusCalls)
	})

	t.Run("принудительно — вызывает БД и очищает буфер", func(t *testing.T) {
		db := &mockUpdateLoadStatus{}
		so := newTestSO(db, &mockGetOrderStatus{}, 10)
		so.updateOrders = []OrderStatusUpdate{{ID: "order1", Status: "NEW"}}

		so.updateDB(true)

		assert.Len(t, db.updateStatusCalls, 1)
		assert.Empty(t, so.updateOrders)
	})

	t.Run("ошибка БД — буфер НЕ очищается", func(t *testing.T) {
		db := &mockUpdateLoadStatus{updateStatusErr: errors.New("db fail")}
		so := newTestSO(db, &mockGetOrderStatus{}, 10)
		so.updateOrders = []OrderStatusUpdate{{ID: "order1", Status: "NEW"}}

		so.updateDB(true)

		assert.Len(t, db.updateStatusCalls, 1)
		assert.Len(t, so.updateOrders, 1, "буфер должен остаться для повтора")
	})
}

// ---------- loadOrders ----------

func TestStatusOrder_loadOrders(t *testing.T) {
	t.Run("успех", func(t *testing.T) {
		db := &mockUpdateLoadStatus{loadOrdersRes: []string{"o1", "o2", "o3"}}
		so := newTestSO(db, &mockGetOrderStatus{}, 10)

		orders, err := so.loadOrders()

		require.NoError(t, err)
		assert.Equal(t, []string{"o1", "o2", "o3"}, orders)
	})

	t.Run("ошибка БД", func(t *testing.T) {
		db := &mockUpdateLoadStatus{loadOrdersErr: errors.New("db fail")}
		so := newTestSO(db, &mockGetOrderStatus{}, 10)

		orders, err := so.loadOrders()

		require.Error(t, err)
		assert.Empty(t, orders)
	})
}

// ---------- хелпер ----------

func ptrF(f float64) *float64 { return &f }
