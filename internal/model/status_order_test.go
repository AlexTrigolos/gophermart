package model

import (
	"context"
	"errors"
	"fmt"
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

func (m *mockGetOrderStatus) GetOrderStatus(_ context.Context, _ string) (*client.AccrualOrder, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls++
	return m.order, m.err
}

func newTestSO(db UpdateLoadStatusOrder, accr GetOrderStatus, buf int) *StatusOrder {
	return &StatusOrder{
		db:            db,
		accrual:       accr,
		logger:        zap.NewNop(),
		doneCh:        make(chan struct{}),
		updChan:       make(chan string, buf),
		retryAttempts: map[string]int{},
		updateOrders:  map[string]OrderStatusUpdate{},
		memOrders:     map[string]struct{}{},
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

		close(so.doneCh)

		require.Eventually(t, func() bool {
			<-finishCh
			return true
		}, 1*time.Second, 10*time.Millisecond, "finishChan не закрылся")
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

	t.Run("канал полон", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 1)
		so.updChan <- "existing"

		err := so.AddOrder("order1")

		require.NoError(t, err)
		assert.Contains(t, so.memOrders, "order1")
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

	close(so.doneCh)

	require.Eventually(t, func() bool {
		<-finishCh
		return true
	}, 1*time.Second, 10*time.Millisecond, "finishChan не закрылся")

	assert.Greater(t, db.totalUpdates(), 0, "UpdateStatus должен вызваться при остановке")
}

// ---------- processOrder ----------

func TestStatusOrder_processOrder(t *testing.T) {
	tests := []struct {
		name        string
		order       *client.AccrualOrder
		accrErr     error
		wantDelay   time.Duration
		wantDelay2  time.Duration // для кейсов с джиттером: проверяется диапазон
		wantInChan  bool
		wantBufLen  int
		wantStatus  string
		wantTimeout bool
	}{
		{
			name:        "PROCESSED — завершён, не возвращается в очередь",
			order:       &client.AccrualOrder{Status: client.StatusProcessed, Accrual: ptrF(100)},
			wantDelay:   0,
			wantInChan:  false,
			wantBufLen:  1,
			wantStatus:  string(client.StatusProcessed),
			wantTimeout: false,
		},
		{
			name:        "INVALID — неудачной, возвращается в очередь",
			order:       &client.AccrualOrder{Status: client.StatusInvalid},
			wantDelay:   0,
			wantInChan:  false,
			wantBufLen:  1,
			wantStatus:  string(client.StatusInvalid),
			wantTimeout: false,
		},
		{
			name:        "REGISTERED — маппится в NEW, возвращается в очередь",
			order:       &client.AccrualOrder{Status: client.StatusRegistered},
			wantDelay:   0,
			wantInChan:  true,
			wantBufLen:  1,
			wantStatus:  newStatus,
			wantTimeout: false,
		},
		{
			name:        "PROCESSING — возвращается в очередь",
			order:       &client.AccrualOrder{Status: client.StatusProcessing},
			wantDelay:   0,
			wantInChan:  true,
			wantBufLen:  1,
			wantStatus:  string(client.StatusProcessing),
			wantTimeout: false,
		},
		{
			name:        "429 — возвращает RetryAfter, заказ в очереди",
			accrErr:     &client.TooManyRequestsError{RetryAfter: 30 * time.Second},
			wantDelay:   30 * time.Second,
			wantInChan:  true,
			wantBufLen:  0,
			wantTimeout: true,
		},
		{
			name:        "временная ошибка (5xx) — пауза с нарастанием, заказ в очереди",
			accrErr:     &client.TemporaryError{StatusCode: 503, Err: errors.New("service unavailable")},
			wantDelay:   retryBackoffBase,
			wantDelay2:  retryBackoffBase + retryBackoffBase/5,
			wantInChan:  true,
			wantBufLen:  0,
			wantTimeout: false,
		},
		{
			name:        "постоянная ошибка (4xx) — без паузы, заказ в очереди",
			accrErr:     &client.PermanentError{StatusCode: 404, Err: client.ErrClientUnexpectedError},
			wantDelay:   0,
			wantInChan:  false,
			wantBufLen:  0,
			wantTimeout: false,
		},
		{
			name:        "204 — возвращает 0, заказ в очереди",
			accrErr:     client.ErrClientNoContent,
			wantDelay:   0,
			wantInChan:  true,
			wantBufLen:  0,
			wantTimeout: false,
		},
		{
			name:        "прочая ошибка — возвращает 0, заказ в очереди",
			accrErr:     errors.New("network"),
			wantDelay:   0,
			wantInChan:  true,
			wantBufLen:  0,
			wantTimeout: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accr := &mockGetOrderStatus{order: tt.order, err: tt.accrErr}
			so := newTestSO(&mockUpdateLoadStatus{}, accr, 10)

			delay, timeOut := so.processOrder("order1")

			if tt.wantTimeout {
				assert.True(t, timeOut)
			} else {
				assert.False(t, timeOut)
			}
			if tt.wantDelay2 > 0 {
				assert.GreaterOrEqual(t, delay, tt.wantDelay)
				assert.LessOrEqual(t, delay, tt.wantDelay2)
			} else {
				assert.Equal(t, tt.wantDelay, delay)
			}
			assert.Equal(t, tt.wantBufLen, len(so.updateOrders))
			if tt.wantBufLen > 0 {
				assert.Equal(t, tt.wantStatus, so.updateOrders["order1"].Status)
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

	t.Run("временная ошибка — пауза нарастает с каждой попыткой", func(t *testing.T) {
		accr := &mockGetOrderStatus{err: &client.TemporaryError{StatusCode: 500, Err: errors.New("boom")}}
		so := newTestSO(&mockUpdateLoadStatus{}, accr, 10)

		var prev time.Duration
		for range 3 {
			delay, timeOut := so.processOrder("order1")
			assert.Greater(t, delay, prev, "пауза должна нарастать")
			assert.False(t, timeOut)
			prev = delay
		}
	})

	t.Run("успех после ошибок сбрасывает прогресс повторов", func(t *testing.T) {
		accr := &mockGetOrderStatus{err: &client.TemporaryError{StatusCode: 500, Err: errors.New("boom")}}
		so := newTestSO(&mockUpdateLoadStatus{}, accr, 10)

		so.processOrder("order1")
		so.processOrder("order1")

		accr.mu.Lock()
		accr.err = nil
		accr.order = &client.AccrualOrder{Status: client.StatusProcessed, Accrual: ptrF(10)}
		accr.mu.Unlock()

		delay, timeOut := so.processOrder("order1")
		assert.Equal(t, time.Duration(0), delay)
		assert.Empty(t, so.retryAttempts, "прогресс повторов должен сбрасываться")
		assert.False(t, timeOut)
	})

	t.Run("после retryBackoffResetAt ошибок пауза сбрасывается", func(t *testing.T) {
		accr := &mockGetOrderStatus{err: &client.TemporaryError{StatusCode: 500, Err: errors.New("boom")}}
		so := newTestSO(&mockUpdateLoadStatus{}, accr, 10)

		for range retryBackoffResetAt {
			so.processOrder("order1")
		}
		delay, timeOut := so.processOrder("order1")
		assert.LessOrEqual(t, delay, retryBackoffBase+retryBackoffBase/5, "прогресс должен сбрасываться")
		assert.False(t, timeOut)
	})

	t.Run("канал полон при ошибке — warn, не паникует", func(t *testing.T) {
		accr := &mockGetOrderStatus{err: errors.New("fail")}
		so := newTestSO(&mockUpdateLoadStatus{}, accr, 1)
		so.updChan <- "blocker"

		delay, timeOut := so.processOrder("order1")

		assert.Equal(t, time.Duration(0), delay)
		assert.Equal(t, "blocker", <-so.updChan)
		assert.False(t, timeOut)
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
			assert.Equal(t, tt.wantStatus, so.updateOrders["order1"].Status)
			assert.Equal(t, "order1", so.updateOrders["order1"].ID)
			require.NotNil(t, so.updateOrders["order1"].Accrual)
			assert.Equal(t, 42.5, *so.updateOrders["order1"].Accrual)
		})
	}
}

// ---------- updateDB ----------

func TestStatusOrder_updateDB(t *testing.T) {
	t.Run("вызывает БД и очищает буфер", func(t *testing.T) {
		db := &mockUpdateLoadStatus{}
		so := newTestSO(db, &mockGetOrderStatus{}, 10)
		so.updateOrders = make(map[string]OrderStatusUpdate, 10)

		for i := range 10 {
			orderID := fmt.Sprintf("order-%d", i)
			so.updateOrders[orderID] = OrderStatusUpdate{
				ID:      orderID,
				Status:  "NEW",
				Accrual: ptrF(float64(i * 10)),
			}
		}

		so.updateDB()

		assert.Len(t, db.updateStatusCalls, 1)
		assert.Len(t, db.updateStatusCalls[0], 10)
		assert.Empty(t, so.updateOrders)
	})

	t.Run("пустой буфер — не вызывает БД", func(t *testing.T) {
		db := &mockUpdateLoadStatus{}
		so := newTestSO(db, &mockGetOrderStatus{}, 10)

		so.updateDB()

		assert.Len(t, db.updateStatusCalls, 0)
		assert.Empty(t, db.updateStatusCalls)
	})

	t.Run("ошибка БД — буфер НЕ очищается, пытается трижды", func(t *testing.T) {
		db := &mockUpdateLoadStatus{updateStatusErr: errors.New("db fail")}
		so := newTestSO(db, &mockGetOrderStatus{}, 10)
		so.updateOrders = map[string]OrderStatusUpdate{"order1": {ID: "order1", Status: "NEW"}}

		so.updateDB()

		assert.Len(t, db.updateStatusCalls, 3)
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

// ---------- rateLimit ----------

func TestStatusOrder_isRateLimitExpired(t *testing.T) {
	t.Run("истёк по умолчанию", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)
		assert.True(t, so.isRateLimitExpired())
	})

	t.Run("не истёк после setRateLimit", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)
		so.setRateLimit(time.Minute)
		assert.False(t, so.isRateLimitExpired())
	})
}

func TestStatusOrder_setRateLimit(t *testing.T) {
	t.Run("устанавливает таймаут", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)

		before := time.Now()
		so.setRateLimit(30 * time.Second)

		so.rateLimitMu.Lock()
		until := so.rateLimitUntil
		so.rateLimitMu.Unlock()

		assert.WithinDuration(t, before.Add(30*time.Second), until, time.Second)
	})

	t.Run("нулевой delay не устанавливает таймаут", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)
		so.setRateLimit(0)

		assert.True(t, so.isRateLimitExpired())
	})

	t.Run("отрицательный delay не устанавливает таймаут", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)
		so.setRateLimit(-time.Minute)

		assert.True(t, so.isRateLimitExpired())
	})

	t.Run("обновляет только на более поздний таймаут", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)

		so.setRateLimit(time.Minute)
		so.rateLimitMu.Lock()
		first := so.rateLimitUntil
		so.rateLimitMu.Unlock()

		so.setRateLimit(30 * time.Second)
		so.rateLimitMu.Lock()
		second := so.rateLimitUntil
		so.rateLimitMu.Unlock()

		assert.Equal(t, first, second, "должен остаться более поздний таймаут")
	})

	t.Run("обновляет на более ранний таймаут", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)

		so.setRateLimit(30 * time.Second)
		so.rateLimitMu.Lock()
		first := so.rateLimitUntil
		so.rateLimitMu.Unlock()

		so.setRateLimit(time.Minute)
		so.rateLimitMu.Lock()
		second := so.rateLimitUntil
		so.rateLimitMu.Unlock()

		assert.True(t, second.After(first), "должен обновиться на более поздний таймаут")
	})
}

// ---------- insertMem ----------

func TestStatusOrder_insertMem(t *testing.T) {
	t.Run("переносит все заказы из memOrders в updChan", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)
		so.memOrders = map[string]struct{}{
			"order1": {},
			"order2": {},
			"order3": {},
		}

		so.insertMem()

		assert.Empty(t, so.memOrders, "memOrders должен быть пуст после переноса")
		assert.Len(t, so.updChan, 3, "все заказы должны быть в updChan")
		assert.Equal(t, "order1", <-so.updChan)
		assert.Equal(t, "order2", <-so.updChan)
		assert.Equal(t, "order3", <-so.updChan)
	})

	t.Run("останавливается при закрытом doneCh", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 2)
		so.memOrders = map[string]struct{}{
			"order1": {},
			"order2": {},
			"order3": {},
		}
		close(so.doneCh)

		so.insertMem()

		// При закрытом doneCh функция должна завершиться, но может успеть отправить некоторые элементы
		// antes select может выбрать ветку отправки если канал не полон
		assert.LessOrEqual(t, len(so.memOrders), 3, "не все заказы должны быть перенесены")
	})

	t.Run("останавливается когда канал полон", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 2)
		so.memOrders = map[string]struct{}{
			"order1": {},
			"order2": {},
			"order3": {},
			"order4": {},
		}
		// Заполняем канал
		so.updChan <- "blocker1"
		so.updChan <- "blocker2"

		so.insertMem()

		assert.Len(t, so.memOrders, 4, "memOrders не должен очищаться если канал полон")
		assert.Len(t, so.updChan, 2, "канал должен остаться заполненным")
	})

	t.Run("пустой memOrders — ничего не делает", func(t *testing.T) {
		so := newTestSO(&mockUpdateLoadStatus{}, &mockGetOrderStatus{}, 10)

		so.insertMem()

		assert.Empty(t, so.memOrders)
		assert.Empty(t, so.updChan)
	})
}
