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

func TestValidateWithdraw(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantErrText string
		wantValue   model.RequestWithdraw
	}{
		{
			name:        "валидный",
			body:        `{"order":"2377225624","sum":751}`,
			wantErrText: "",
			wantValue:   model.RequestWithdraw{Order: "2377225624", Sum: 751},
		},
		{
			name:        "передан не json",
			body:        "",
			wantErrText: "не можем декодировать JSON тело запроса",
			wantValue:   model.RequestWithdraw{},
		},
		{
			name:        "не передан номер заказа",
			body:        `{"order":"","sum":751}`,
			wantErrText: "передан пустой номер заказа",
			wantValue:   model.RequestWithdraw{Order: "", Sum: 751},
		},
		{
			name:        "нулевая сумма",
			body:        `{"order":"2377225624","sum":0}`,
			wantErrText: "сумма списания должна быть больше нуля",
			wantValue:   model.RequestWithdraw{Order: "2377225624", Sum: 0},
		},
		{
			name:        "отрицательная сумма",
			body:        `{"order":"2377225624","sum":-10}`,
			wantErrText: "сумма списания должна быть больше нуля",
			wantValue:   model.RequestWithdraw{Order: "2377225624", Sum: -10},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rBody := io.NopCloser(strings.NewReader(tt.body))
			value, err := ValidateWithdraw(httptest.NewRecorder(), rBody)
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
