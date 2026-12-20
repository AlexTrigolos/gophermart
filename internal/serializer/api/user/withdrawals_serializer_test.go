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

func TestNewWithdrawalsSerializer(t *testing.T) {
	logger := zap.NewNop()

	s := NewWithdrawalsSerializer(logger)

	require.NotNil(t, s)
	assert.Equal(t, logger, s.logger)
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
		{
			name:        "нет списаний — 204",
			withdrawals: []model.UserWithdrawal{},
			want:        want{statusCode: http.StatusNoContent},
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
			name:        "NaN в сумме — кодировка падает, 500",
			withdrawals: []model.UserWithdrawal{{Order: "2377225624", Sum: math.NaN(), ProcessedAt: "2020-12-09T16:09:57Z"}},
			want: want{
				statusCode:  http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				response:    "Internal Server Error\n",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewWithdrawalsSerializer(zap.NewNop())
			w := httptest.NewRecorder()

			s.Serialize(w, tt.withdrawals, tt.err)

			assert.Equal(t, tt.want.statusCode, w.Code)
			assert.Equal(t, tt.want.contentType, w.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, w.Body.String())
		})
	}
}
