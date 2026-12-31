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

func TestValidateText(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantText string
		wantCode int
	}{
		{
			name:     "валидный",
			body:     `563289573892`,
			wantText: "",
			wantCode: 0,
		},
		{
			name:     "передан слишком длинный url",
			body:     strings.Repeat("a", 1025),
			wantText: "тело запроса слишком большое",
			wantCode: http.StatusRequestEntityTooLarge,
		},
		{
			name:     "передано пустое тело",
			body:     "",
			wantText: "тело запроса пустое",
			wantCode: http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rBody := io.NopCloser(strings.NewReader(tt.body))
			value, err := ValidateText(httptest.NewRecorder(), rBody)
			if err != nil {
				require.NotNil(t, err)
				assert.Equal(t, "", value)
				assert.Equal(t, tt.wantText, err.Text)
				assert.Equal(t, tt.wantCode, err.Code)
			} else {
				require.Nil(t, err)
				assert.Equal(t, tt.body, value)
				assert.Nil(t, err)
			}
		})
	}
}
