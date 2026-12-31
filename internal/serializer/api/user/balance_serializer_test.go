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

func TestNewBalanceSerializer(t *testing.T) {
	s := NewBalanceSerializer()
	require.NotNil(t, s)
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewBalanceSerializer()
			w := httptest.NewRecorder()

			var buf bytes.Buffer
			err := json.NewEncoder(&buf).Encode(tt.balance)
			require.Nil(t, err)

			s.Serialize(w, buf)

			assert.Equal(t, tt.want.statusCode, w.Code)
			assert.Equal(t, tt.want.contentType, w.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, w.Body.String())
		})
	}
}
