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

func TestNewOrdersSerializer(t *testing.T) {
	logger := zap.NewNop()

	s := NewOrdersSerializer(logger)

	require.NotNil(t, s)
	assert.Equal(t, logger, s.logger)
}

func TestOrdersSerializer_Serialize(t *testing.T) {
	acc := 500.0
	nan := math.NaN()
	type want struct {
		statusCode  int
		contentType string
		response    string
	}
	tests := []struct {
		name   string
		orders []model.UserOrder
		err    error
		want   want
	}{
		{
			name: "список заказов",
			orders: []model.UserOrder{
				{Number: "9278923470", Status: "PROCESSED", Accrual: &acc, UploadedAt: "2020-12-10T15:15:45Z"},
				{Number: "12345678903", Status: "PROCESSING", UploadedAt: "2020-12-10T15:12:01Z"},
			},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "application/json",
				response: `[{"number":"9278923470","status":"PROCESSED","accrual":500,"uploaded_at":"2020-12-10T15:15:45Z"},` +
					`{"number":"12345678903","status":"PROCESSING","uploaded_at":"2020-12-10T15:12:01Z"}]` + "\n",
			},
		},
		{
			name:   "нет заказов — 204",
			orders: []model.UserOrder{},
			want:   want{statusCode: http.StatusNoContent},
		},
		{
			name: "ошибка получения списка — 500",
			err:  errors.New("сбой БД"),
			want: want{
				statusCode:  http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				response:    "Internal Server Error\n",
			},
		},
		{
			name:   "NaN в начислении — кодировка падает, 500",
			orders: []model.UserOrder{{Number: "9278923470", Status: "PROCESSED", Accrual: &nan, UploadedAt: "2020-12-10T15:15:45Z"}},
			want: want{
				statusCode:  http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				response:    "Internal Server Error\n",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewOrdersSerializer(zap.NewNop())
			w := httptest.NewRecorder()

			s.Serialize(w, tt.orders, tt.err)

			assert.Equal(t, tt.want.statusCode, w.Code)
			assert.Equal(t, tt.want.contentType, w.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, w.Body.String())
		})
	}
}
