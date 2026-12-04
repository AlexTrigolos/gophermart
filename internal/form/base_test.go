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

func TestValidate(t *testing.T) {
	type TestReq struct {
		Login   string `json:"login"`
		Balance string `json:"balance"`
	}

	tests := []struct {
		name     string
		body     string
		wantText string
		wantCode int
	}{
		{
			name:     "валидный",
			body:     `{"login":"alex","balance":"100.30"}`,
			wantText: "",
			wantCode: 0,
		},
		{
			name:     "передан не json",
			body:     "",
			wantText: "не можем декодировать JSON тело запроса",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "передан слишком длинный url",
			body:     `{"login":"` + strings.Repeat("a", 1020) + `"}`,
			wantText: "тело запроса слишком большое",
			wantCode: http.StatusRequestEntityTooLarge,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rBody := io.NopCloser(strings.NewReader(tt.body))
			value, err := Validate[TestReq](httptest.NewRecorder(), rBody)
			if err != nil {
				require.NotNil(t, err)
				assert.Equal(t, TestReq{Login: "", Balance: ""}, value)
				assert.Equal(t, tt.wantText, err.Text)
				assert.Equal(t, tt.wantCode, err.Code)
			} else {
				require.Nil(t, err)
				assert.Equal(t, TestReq{Login: "alex", Balance: "100.30"}, value)
				assert.Nil(t, err)
			}
		})
	}
}
