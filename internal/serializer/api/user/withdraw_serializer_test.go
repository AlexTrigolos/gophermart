package serializer_api_user

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewWithdrawSerializer(t *testing.T) {
	logger := zap.NewNop()

	s := NewWithdrawSerializer(logger)

	require.NotNil(t, s)
	assert.Equal(t, logger, s.logger)
}

func TestWithdrawSerializer_Serialize(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
		response    string
	}
	tests := []struct {
		name string
		err  error
		want want
	}{
		{
			name: "удачное списание",
			want: want{statusCode: http.StatusOK},
		},
		{
			name: "неверный номер заказа — 422",
			err:  service.ErrNotValidOrderID,
			want: want{
				statusCode:  http.StatusUnprocessableEntity,
				contentType: "text/plain; charset=utf-8",
				response:    "Unprocessable Entity\n",
			},
		},
		{
			name: "недостаточно средств — 402",
			err:  model.ErrInsufficientFunds,
			want: want{
				statusCode:  http.StatusPaymentRequired,
				contentType: "text/plain; charset=utf-8",
				response:    "Payment Required\n",
			},
		},
		{
			name: "прочая ошибка сервиса — 500",
			err:  errors.New("boom"),
			want: want{
				statusCode:  http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				response:    "Internal Server Error\n",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewWithdrawSerializer(zap.NewNop())
			w := httptest.NewRecorder()

			s.Serialize(w, tt.err)

			assert.Equal(t, tt.want.statusCode, w.Code)
			assert.Equal(t, tt.want.contentType, w.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, w.Body.String())
		})
	}
}