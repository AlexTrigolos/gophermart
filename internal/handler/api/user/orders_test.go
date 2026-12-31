package handlerapiuser

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/model"
	serializerapiuser "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"github.com/go-chi/chi/v5"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type mockGetOrdersService struct {
	orders []model.UserOrder
	err    error

	called  bool
	gotUser string
}

func (m *mockGetOrdersService) GetOrders(ctx context.Context, userID string) ([]model.UserOrder, error) {
	m.called = true
	m.gotUser = userID
	return m.orders, m.err
}

func TestNewOrders(t *testing.T) {
	logger := zap.NewNop()
	svc := &mockGetOrdersService{}

	o := NewGetOrders(svc, logger)

	require.NotNil(t, o)
	assert.Equal(t, svc, o.orders)
	assert.NotNil(t, o.serializer)
	assert.Equal(t, logger, o.logger)
}

func TestOrders_OrdersHandler(t *testing.T) {
	acc := 500.0
	type want struct {
		statusCode  int
		contentType string
		response    string
	}
	tests := []struct {
		name        string
		userID      string // "" — userID не кладём в контекст
		svc         *mockGetOrdersService
		want        want
		wantService bool
	}{
		{
			name:   "список заказов",
			userID: "user-1",
			svc: &mockGetOrdersService{orders: []model.UserOrder{
				{Number: "9278923470", Status: "PROCESSED", Accrual: &acc, UploadedAt: "2020-12-10T15:15:45Z"},
				{Number: "12345678903", Status: "PROCESSING", UploadedAt: "2020-12-10T15:12:01Z"},
			}},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "application/json",
				response: `[{"number":"9278923470","status":"PROCESSED","accrual":500,"uploaded_at":"2020-12-10T15:15:45Z"},` +
					`{"number":"12345678903","status":"PROCESSING","uploaded_at":"2020-12-10T15:12:01Z"}]` + "\n",
			},
			wantService: true,
		},
		{
			name:        "нет заказов — 204",
			userID:      "user-1",
			svc:         &mockGetOrdersService{orders: []model.UserOrder{}},
			want:        want{statusCode: http.StatusNoContent},
			wantService: true,
		},
		{
			name:        "нет userID в контексте — 401",
			userID:      "",
			svc:         &mockGetOrdersService{},
			want:        want{statusCode: http.StatusUnauthorized, contentType: "text/plain; charset=utf-8", response: "Unauthorized\n"},
			wantService: false,
		},
		{
			name:        "ошибка сервиса — 500",
			userID:      "user-1",
			svc:         &mockGetOrdersService{err: errors.New("boom")},
			want:        want{statusCode: http.StatusInternalServerError, contentType: "text/plain; charset=utf-8", response: "Internal Server Error\n"},
			wantService: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := GetOrders{orders: tt.svc, serializer: serializerapiuser.NewOrdersSerializer(), logger: zap.NewNop()}

			router := chi.NewRouter()
			if tt.userID != "" {
				router.Use(withUserID(tt.userID))
			}
			router.Get("/api/user/orders", o.GetOrdersHandler)

			srv := httptest.NewServer(router)
			defer srv.Close()

			resp, err := resty.New().R().Get(srv.URL + "/api/user/orders")
			require.NoError(t, err)

			assert.Equal(t, tt.want.statusCode, resp.StatusCode())
			assert.Equal(t, tt.want.contentType, resp.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, string(resp.Body()))

			assert.Equal(t, tt.wantService, tt.svc.called)
			if tt.wantService {
				assert.Equal(t, "user-1", tt.svc.gotUser)
			}
		})
	}
}
