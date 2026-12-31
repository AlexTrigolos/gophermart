package handlerapiuser

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/config/middleware"
	"github.com/AlexTrigolos/gophermart/internal/model"
	serializerapiuser "github.com/AlexTrigolos/gophermart/internal/serializer/api/user"
	"github.com/go-chi/chi/v5"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// Кука, которую SignedCookieMiddleware кладёт в контекст под ключом AuthKeyName.
const validUserID = "dc2ee267-d789-48dd-a52d-243be81729bb"

type MockBalanceOK struct{}

func (*MockBalanceOK) UserBalance(ctx context.Context, userID string) (*model.UserBalance, error) {
	return &model.UserBalance{
		Balance:   1250.50,
		Withdrawn: 300.00,
	}, nil
}

type MockBalanceError struct{}

func (*MockBalanceError) UserBalance(ctx context.Context, userID string) (*model.UserBalance, error) {
	return nil, errors.New("сбой БД")
}

func TestNewBalance(t *testing.T) {
	logger := zap.NewNop()
	t.Run("создать новый Balance", func(t *testing.T) {
		mock := &MockBalanceOK{}
		b := NewBalance(mock, logger)
		require.IsType(t, &Balance{}, b)
		assert.Equal(t, mock, b.balance)
		assert.NotNil(t, b.serializer)
		assert.Equal(t, logger, b.logger)
	})
}

func TestBalance_BalanceHandler(t *testing.T) {
	logger := zap.NewNop()
	handler := chi.NewRouter()

	type want struct {
		statusCode  int
		contentType string
		response    string
	}
	tests := []struct {
		name    string
		userID  string // пустая строка — куки нет, middleware не положил userID в контекст
		balance BalanceInfo
		want    want
	}{
		{
			name:    "удачный запрос баланса",
			userID:  validUserID,
			balance: &MockBalanceOK{},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "application/json",
				response:    "{\"current\":1250.5,\"withdrawn\":300}\n",
			},
		},
		{
			name:    "пользователь не авторизован — 401",
			userID:  "",
			balance: &MockBalanceOK{},
			want: want{
				statusCode:  http.StatusUnauthorized,
				contentType: "text/plain; charset=utf-8",
				response:    "Unauthorized\n",
			},
		},
		{
			name:    "ошибка получения баланса — 500",
			userID:  validUserID,
			balance: &MockBalanceError{},
			want: want{
				statusCode:  http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				response:    "Internal Server Error\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := Balance{balance: tt.balance, serializer: serializerapiuser.NewBalanceSerializer(), logger: logger}

			handler.Get("/api/user/balance", func(w http.ResponseWriter, r *http.Request) {
				if tt.userID != "" {
					r = r.WithContext(context.WithValue(r.Context(), middleware.AuthKeyName, tt.userID))
				}
				b.BalanceHandler(w, r)
			})

			srv := httptest.NewServer(handler)
			defer srv.Close()

			req := resty.New().R()
			req.Method = http.MethodGet
			req.URL = srv.URL + "/api/user/balance"

			resp, err := req.Send()
			require.NoError(t, err)

			assert.Equal(t, tt.want.statusCode, resp.StatusCode())
			assert.Equal(t, tt.want.contentType, resp.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, string(resp.Body()))
		})
	}
}
