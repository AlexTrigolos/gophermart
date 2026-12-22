package form

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateOrder(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		want     string
		wantText string
		wantCode int
	}{
		{
			name:     "валидный",
			body:     `563289573892`,
			want:     "563289573892",
			wantText: "",
			wantCode: 0,
		},
		{
			name:     "номер произвольной длины",
			body:     `123456789012345678901234567890`,
			want:     "123456789012345678901234567890",
			wantText: "",
			wantCode: 0,
		},
		{
			name:     "ведущие нули сохраняются",
			body:     `0001234567890`,
			want:     "0001234567890",
			wantText: "",
			wantCode: 0,
		},
		{
			name:     "пробелы и перевод строки обрезаются",
			body:     "563289573892\n",
			want:     "563289573892",
			wantText: "",
			wantCode: 0,
		},
		{
			name:     "имеет не только числа",
			body:     `563289573892AAA`,
			wantText: "номер заказа включает не только числа",
			wantCode: http.StatusUnprocessableEntity,
		},
		{
			name:     "пустой",
			body:     "",
			wantText: "тело запроса пустое",
			wantCode: http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rBody := io.NopCloser(strings.NewReader(tt.body))
			value, err := ValidateOrder(httptest.NewRecorder(), rBody)
			if err != nil {
				require.NotNil(t, err)
				assert.Equal(t, "", value)
				assert.Equal(t, tt.wantText, err.Text)
				assert.Equal(t, tt.wantCode, err.Code)
			} else {
				require.Nil(t, err)
				assert.Equal(t, tt.want, value)
			}
		})
	}
}
