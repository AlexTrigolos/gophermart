package handlerapiuser

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/model"
	serializerapiuser "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type mockWithdrawService struct {
	err error

	called  bool
	gotUser string
	gotID   string
	gotSum  float64
}

func (m *mockWithdrawService) Withdraw(ctx context.Context, userID, orderID string, sum float64) error {
	m.called = true
	m.gotUser = userID
	m.gotID = orderID
	m.gotSum = sum
	return m.err
}

func TestNewWithdraw(t *testing.T) {
	logger := zap.NewNop()
	svc := &mockWithdrawService{}

	wd := NewWithdraw(svc, logger)

	require.NotNil(t, wd)
	assert.Equal(t, svc, wd.withdraw)
	assert.NotNil(t, wd.serializer)
	assert.Equal(t, logger, wd.logger)
}

func TestWithdraw_WithdrawHandler(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
		response    string
	}
	tests := []struct {
		name        string
		body        string
		userID      string // "" — userID не кладём в контекст
		svc         *mockWithdrawService
		want        want
		wantService bool
		wantOrder   string
	}{
		{
			name:        "удачное списание",
			body:        `{"order":"4532015112830366","sum":751}`,
			userID:      "user-1",
			svc:         &mockWithdrawService{},
			want:        want{statusCode: http.StatusOK},
			wantService: true,
			wantOrder:   "4532015112830366",
		},
		{
			name:        "нет userID в контексте — 401",
			body:        `{"order":"4532015112830366","sum":751}`,
			userID:      "",
			svc:         &mockWithdrawService{},
			want:        want{statusCode: http.StatusUnauthorized, contentType: "text/plain; charset=utf-8", response: "Unauthorized\n"},
			wantService: false,
		},
		{
			name:        "невалидное тело — 400",
			body:        `{"order":"","sum":751}`,
			userID:      "user-1",
			svc:         &mockWithdrawService{},
			want:        want{statusCode: http.StatusBadRequest, contentType: "text/plain; charset=utf-8", response: "передан пустой номер заказа\n"},
			wantService: false,
		},
		{
			name:        "неверный номер заказа — 422",
			body:        `{"order":"1234567812345678","sum":751}`,
			userID:      "user-1",
			svc:         &mockWithdrawService{err: service.ErrNotValidOrderID},
			want:        want{statusCode: http.StatusUnprocessableEntity, contentType: "text/plain; charset=utf-8", response: "Unprocessable Entity\n"},
			wantService: true,
			wantOrder:   "1234567812345678",
		},
		{
			name:        "недостаточно средств — 402",
			body:        `{"order":"4532015112830366","sum":751}`,
			userID:      "user-1",
			svc:         &mockWithdrawService{err: model.ErrInsufficientFunds},
			want:        want{statusCode: http.StatusPaymentRequired, contentType: "text/plain; charset=utf-8", response: "Payment Required\n"},
			wantService: true,
			wantOrder:   "4532015112830366",
		},
		{
			name:        "прочая ошибка сервиса — 500",
			body:        `{"order":"4532015112830366","sum":751}`,
			userID:      "user-1",
			svc:         &mockWithdrawService{err: errors.New("boom")},
			want:        want{statusCode: http.StatusInternalServerError, contentType: "text/plain; charset=utf-8", response: "Internal Server Error\n"},
			wantService: true,
			wantOrder:   "4532015112830366",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wd := Withdraw{withdraw: tt.svc, serializer: serializerapiuser.NewWithdrawSerializer(), logger: zap.NewNop()}

			router := chi.NewRouter()
			if tt.userID != "" {
				router.Use(withUserID(tt.userID))
			}
			router.Post("/api/user/balance/withdraw", wd.WithdrawHandler)

			srv := httptest.NewServer(router)
			defer srv.Close()

			resp, err := resty.New().R().
				SetHeader("Content-Type", "application/json").
				SetBody(tt.body).
				Post(srv.URL + "/api/user/balance/withdraw")
			require.NoError(t, err)

			assert.Equal(t, tt.want.statusCode, resp.StatusCode())
			assert.Equal(t, tt.want.contentType, resp.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, string(resp.Body()))

			assert.Equal(t, tt.wantService, tt.svc.called)
			if tt.wantService {
				assert.Equal(t, "user-1", tt.svc.gotUser)
				assert.Equal(t, tt.wantOrder, tt.svc.gotID)
				assert.Equal(t, 751.0, tt.svc.gotSum)
			}
		})
	}
}
