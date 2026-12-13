package client

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewAccrualClient(t *testing.T) {
	baseURL, client, logger := "http://localhost:8080", http.Client{Timeout: 30 * time.Second}, zap.NewNop()
	t.Run("создать новый AccrualClient", func(t *testing.T) {
		newAccrualClient := NewAccrualClient(baseURL, logger)

		expectedAccrualClient := &AccrualClient{baseURL: baseURL, client: &client, logger: logger}
		assert.Equal(t, expectedAccrualClient, newAccrualClient)
	})
}

func TestAccrualClient_GetOrderStatus(t *testing.T) {
	handler := chi.NewRouter()
	accrual := float64(500)
	orderID := "1234"

	tests := []struct {
		name       string
		status     int
		respStatus AccrualStatus
		accrual    float64
		want       *AccrualOrder
		wantErr    error
	}{
		{
			name:       "удачно",
			status:     http.StatusOK,
			respStatus: StatusRegistered,
			accrual:    accrual,
			want:       &AccrualOrder{Order: "1234", Status: StatusRegistered, Accrual: &accrual},
			wantErr:    nil,
		},
		{
			name:       "нет контента",
			status:     http.StatusNoContent,
			respStatus: StatusProcessing,
			want:       nil,
			wantErr:    ErrClientNoContent,
		},
		{
			name:       "много запросов",
			status:     http.StatusTooManyRequests,
			respStatus: StatusInvalid,
			accrual:    accrual,
			want:       nil,
			wantErr:    &TooManyRequestsError{RetryAfter: 60 * time.Second, Body: ErrClientTooManyRequests.Error()},
		},
		{
			name:       "внутренняя ошибка",
			status:     http.StatusInternalServerError,
			respStatus: StatusProcessed,
			accrual:    accrual,
			want:       nil,
			wantErr:    ErrClientInternalServerError,
		},
		{
			name:       "неожиданная ошибка",
			status:     http.StatusNetworkAuthenticationRequired,
			respStatus: StatusRegistered,
			accrual:    accrual,
			want:       nil,
			wantErr:    ErrClientUnexpectedError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler.Get("/api/orders/"+orderID, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Retry-After", "60") // нужен только для 429
				w.WriteHeader(tt.status)
				w.Write([]byte(`{"order":"` + orderID + `","status":"` + string(tt.respStatus) + `","accrual":` + strconv.FormatFloat(tt.accrual, 'f', -1, 64) + `}`))
			})
			srv := httptest.NewServer(handler)
			defer srv.Close()

			ac := NewAccrualClient(srv.URL, zap.NewNop())
			got, err := ac.GetOrderStatus(orderID)
			if tt.wantErr == nil {
				require.NoError(t, err)
				assert.Equal(t, tt.want.Order, got.Order)
				assert.Equal(t, tt.want.Status, got.Status)
				assert.Equal(t, *tt.want.Accrual, *got.Accrual)
			} else {
				require.Error(t, err)
				assert.Equal(t, tt.wantErr, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestAccrualClient_handleOK(t *testing.T) {
	ac := NewAccrualClient("http://localhost:8080", zap.NewNop())

	tests := []struct {
		name    string
		order   string
		status  AccrualStatus
		accrual float64
		err     bool
	}{
		{
			name:    "удачно",
			order:   "1234",
			status:  StatusRegistered,
			accrual: 500,
			err:     false,
		},
		{
			name:    "удачно float",
			order:   "1234",
			status:  StatusProcessed,
			accrual: 123.321,
			err:     false,
		},
		{
			name:    "не валидный json",
			order:   "\"1234",
			status:  StatusInvalid,
			accrual: 500,
			err:     true,
		},
		{
			name:   "нет подсчета",
			order:  "\"1234",
			status: StatusProcessing,
			err:    true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(
					`{"order":"` + tt.order + `","status":"` + string(tt.status) +
						`","accrual":` + strconv.FormatFloat(tt.accrual, 'f', -1, 64) + `}`,
				)),
			}
			res, err := ac.handleOK(resp)
			if !tt.err {
				require.NoError(t, err)
				assert.Equal(t, &AccrualOrder{
					Order:   tt.order,
					Status:  tt.status,
					Accrual: &tt.accrual,
				}, res)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestAccrualClient_handleTooManyRequests(t *testing.T) {
	ac := NewAccrualClient("http://localhost:8080", zap.NewNop())
	t.Run("возвращает TooManyRequestsError", func(t *testing.T) {
		resp := &http.Response{
			Header: http.Header{
				"Retry-After": []string{"60"},
			},
		}
		err := ac.handleTooManyRequests(resp)
		expected := &TooManyRequestsError{RetryAfter: 60 * time.Second, Body: ErrClientTooManyRequests.Error()}
		require.Equal(t, expected, err)
	})
}

func TestAccrualClient_parseRetryAfter(t *testing.T) {
	ac := NewAccrualClient("http://localhost:8080", zap.NewNop())

	tests := []struct {
		name string
		h    string
		want time.Duration
	}{
		{
			name: "пустая строка",
			h:    "",
			want: 60 * time.Second,
		},
		{
			name: "не число",
			h:    "abc",
			want: 60 * time.Second,
		},
		{
			name: "меньше 0",
			h:    "-1",
			want: 60 * time.Second,
		},
		{
			name: "ваидный",
			h:    "123",
			want: 123 * time.Second,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ac.parseRetryAfter(tt.h)
			assert.Equal(t, tt.want, got)
		})
	}
}
