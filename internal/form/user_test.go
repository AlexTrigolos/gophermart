package form

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateUser(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantErrText string
		wantValue   model.RequestUser
	}{
		{
			name:        "валидный",
			body:        `{"login":"alex","password":"qwerty123"}`,
			wantErrText: "",
			wantValue:   model.RequestUser{Login: "alex", Password: "qwerty123"},
		},
		{
			name:        "передан не json",
			body:        "avc",
			wantErrText: "не можем декодировать JSON тело запроса",
			wantValue:   model.RequestUser{Login: "", Password: ""},
		},
		{
			name:        "не передан логин",
			body:        `{"login":"","password":"qwerty123"}`,
			wantErrText: "переданный вами login пустой",
			wantValue:   model.RequestUser{Login: "", Password: "qwerty123"},
		},
		{
			name:        "передан длинный логин",
			body:        `{"login":"` + strings.Repeat("a", 256) + `","password":"qwerty123"}`,
			wantErrText: "переданный вами login слишком длинный",
			wantValue:   model.RequestUser{Login: strings.Repeat("a", 256), Password: "qwerty123"},
		},
		{
			name:        "не передан пароль",
			body:        `{"login":"alex","password":""}`,
			wantErrText: "переданный вами password пустой",
			wantValue:   model.RequestUser{Login: "alex", Password: ""},
		},
		{
			name:        "не передан пароль",
			body:        `{"login":"alex","password":"` + strings.Repeat("a", 73) + `"}`,
			wantErrText: "переданный вами password слишком длинный",
			wantValue:   model.RequestUser{Login: "alex", Password: strings.Repeat("a", 73)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rBody := io.NopCloser(strings.NewReader(tt.body))
			value, err := ValidateUser(httptest.NewRecorder(), rBody)
			assert.Equal(t, tt.wantValue, value)
			if err != nil {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantErrText, err.Text)
				assert.Equal(t, http.StatusBadRequest, err.Code)
			} else {
				require.Nil(t, err)
			}
		})
	}
}
