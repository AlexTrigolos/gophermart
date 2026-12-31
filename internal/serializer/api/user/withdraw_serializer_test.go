package serializerapiuser

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWithdrawSerializer(t *testing.T) {
	s := NewWithdrawSerializer()

	require.NotNil(t, s)
}

func TestWithdrawSerializer_Serialize(t *testing.T) {
	type want struct {
		statusCode int
	}
	tests := []struct {
		name string
		want want
	}{
		{
			name: "успешное списание",
			want: want{
				statusCode: http.StatusOK,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewWithdrawSerializer()
			w := httptest.NewRecorder()

			s.Serialize(w)

			assert.Equal(t, tt.want.statusCode, w.Code)
		})
	}
}
