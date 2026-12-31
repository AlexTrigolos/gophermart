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

type mockGetWithdrawalsService struct {
	withdrawals []model.UserWithdrawal
	err         error

	called  bool
	gotUser string
}

func (m *mockGetWithdrawalsService) UserWithdrawals(ctx context.Context, userID string) ([]model.UserWithdrawal, error) {
	m.called = true
	m.gotUser = userID
	return m.withdrawals, m.err
}

func TestNewGetWithdrawals(t *testing.T) {
	logger := zap.NewNop()
	svc := &mockGetWithdrawalsService{}

	gw := NewGetWithdrawals(svc, logger)

	require.NotNil(t, gw)
	assert.Equal(t, svc, gw.withdrawals)
	assert.NotNil(t, gw.serializer)
	assert.Equal(t, logger, gw.logger)
}

func TestGetWithdrawals_GetWithdrawalsHandler(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
		response    string
	}
	tests := []struct {
		name        string
		userID      string // "" — userID не кладём в контекст
		svc         *mockGetWithdrawalsService
		want        want
		wantService bool
	}{
		{
			name:   "список списаний",
			userID: "user-1",
			svc: &mockGetWithdrawalsService{withdrawals: []model.UserWithdrawal{
				{Order: "2377225624", Sum: 500, ProcessedAt: "2020-12-09T16:09:57Z"},
				{Order: "4532015112830366", Sum: 751.5, ProcessedAt: "2020-12-09T16:08:10Z"},
			}},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "application/json",
				response: `[{"order":"2377225624","sum":500,"processed_at":"2020-12-09T16:09:57Z"},` +
					`{"order":"4532015112830366","sum":751.5,"processed_at":"2020-12-09T16:08:10Z"}]` + "\n",
			},
			wantService: true,
		},
		{
			name:        "нет списаний — 204",
			userID:      "user-1",
			svc:         &mockGetWithdrawalsService{withdrawals: []model.UserWithdrawal{}},
			want:        want{statusCode: http.StatusNoContent},
			wantService: true,
		},
		{
			name:        "нет userID в контексте — 401",
			userID:      "",
			svc:         &mockGetWithdrawalsService{},
			want:        want{statusCode: http.StatusUnauthorized, contentType: "text/plain; charset=utf-8", response: "Unauthorized\n"},
			wantService: false,
		},
		{
			name:        "ошибка сервиса — 500",
			userID:      "user-1",
			svc:         &mockGetWithdrawalsService{err: errors.New("boom")},
			want:        want{statusCode: http.StatusInternalServerError, contentType: "text/plain; charset=utf-8", response: "Internal Server Error\n"},
			wantService: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gw := GetWithdrawals{withdrawals: tt.svc, serializer: serializerapiuser.NewWithdrawalsSerializer(), logger: zap.NewNop()}

			router := chi.NewRouter()
			if tt.userID != "" {
				router.Use(withUserID(tt.userID))
			}
			router.Get("/api/user/withdrawals", gw.GetWithdrawalsHandler)

			srv := httptest.NewServer(router)
			defer srv.Close()

			resp, err := resty.New().R().Get(srv.URL + "/api/user/withdrawals")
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
