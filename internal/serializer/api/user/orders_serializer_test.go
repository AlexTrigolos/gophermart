package serializerapiuser

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewOrdersSerializer(t *testing.T) {
	s := NewOrdersSerializer()

	require.NotNil(t, s)
}

func TestOrdersSerializer_Serialize(t *testing.T) {
	acc := 500.0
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewOrdersSerializer()
			w := httptest.NewRecorder()

			var buf bytes.Buffer
			err := json.NewEncoder(&buf).Encode(tt.orders)
			require.Nil(t, err)

			s.Serialize(w, buf)

			assert.Equal(t, tt.want.statusCode, w.Code)
			assert.Equal(t, tt.want.contentType, w.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, w.Body.String())
		})
	}
}
