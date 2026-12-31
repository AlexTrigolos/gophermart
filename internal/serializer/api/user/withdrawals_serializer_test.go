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

func TestNewWithdrawalsSerializer(t *testing.T) {
	s := NewWithdrawalsSerializer()

	require.NotNil(t, s)
}

func TestWithdrawalsSerializer_Serialize(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
		response    string
	}
	tests := []struct {
		name        string
		withdrawals []model.UserWithdrawal
		err         error
		want        want
	}{
		{
			name: "список списаний",
			withdrawals: []model.UserWithdrawal{
				{Order: "2377225624", Sum: 500, ProcessedAt: "2020-12-09T16:09:57Z"},
				{Order: "4532015112830366", Sum: 751.5, ProcessedAt: "2020-12-09T16:08:10Z"},
			},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "application/json",
				response: `[{"order":"2377225624","sum":500,"processed_at":"2020-12-09T16:09:57Z"},` +
					`{"order":"4532015112830366","sum":751.5,"processed_at":"2020-12-09T16:08:10Z"}]` + "\n",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewWithdrawalsSerializer()
			w := httptest.NewRecorder()

			var buf bytes.Buffer
			err := json.NewEncoder(&buf).Encode(tt.withdrawals)
			require.Nil(t, err)

			s.Serialize(w, buf)

			assert.Equal(t, tt.want.statusCode, w.Code)
			assert.Equal(t, tt.want.contentType, w.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, w.Body.String())
		})
	}
}
