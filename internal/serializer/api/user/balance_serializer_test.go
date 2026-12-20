package serializer_api_user

import (
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewBalanceSerializer(t *testing.T) {
	logger := zap.NewNop()

	s := NewBalanceSerializer(logger)

	require.NotNil(t, s)
	assert.Equal(t, logger, s.logger)
}

func TestBalanceSerializer_Serialize(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
		response    string
	}
	tests := []struct {
		name    string
		balance *model.UserBalance
		err     error
		want    want
	}{
		{
			name:    "баланс пользователя",
			balance: &model.UserBalance{Balance: 1250.50, Withdrawn: 300.00},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "application/json",
				response:    `{"current":1250.5,"withdrawn":300}` + "\n",
			},
		},
		{
			name: "ошибка получения баланса — 500",
			err:  errors.New("сбой БД"),
			want: want{
				statusCode:  http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				response:    "Internal Server Error\n",
			},
		},
		{
			name:    "NaN в балансе — кодировка падает, 500",
			balance: &model.UserBalance{Balance: math.NaN(), Withdrawn: 300.00},
			want: want{
				statusCode:  http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				response:    "Internal Server Error\n",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewBalanceSerializer(zap.NewNop())
			w := httptest.NewRecorder()

			s.Serialize(w, tt.balance, tt.err)

			assert.Equal(t, tt.want.statusCode, w.Code)
			assert.Equal(t, tt.want.contentType, w.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, w.Body.String())
		})
	}
}
