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

func TestValidateWithdraw(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantErrText string
		wantValue   ValidatedWithdraw
	}{
		{
			name:        "валидный",
			body:        `{"order":"2377225624","sum":751}`,
			wantErrText: "",
			wantValue:   ValidatedWithdraw{Order: "2377225624", Sum: 751},
		},
		{
			name:        "передан не json",
			body:        "",
			wantErrText: "тело запроса пустое",
			wantValue:   ValidatedWithdraw{},
		},
		{
			name:        "не передан номер заказа",
			body:        `{"order":"","sum":751}`,
			wantErrText: "передан пустой номер заказа",
			wantValue:   ValidatedWithdraw{Order: ""},
		},
		{
			name:        "нулевая сумма",
			body:        `{"order":"2377225624","sum":0}`,
			wantErrText: "сумма списания должна быть положительным числом не более чем с двумя знаками после запятой",
			wantValue:   ValidatedWithdraw{Order: "2377225624"},
		},
		{
			name:        "отрицательная сумма",
			body:        `{"order":"2377225624","sum":-10}`,
			wantErrText: "сумма списания должна быть положительным числом не более чем с двумя знаками после запятой",
			wantValue:   ValidatedWithdraw{Order: "2377225624"},
		},
		{
			name:        "два знака после запятой — валидно",
			body:        `{"order":"2377225624","sum":751.99}`,
			wantErrText: "",
			wantValue:   ValidatedWithdraw{Order: "2377225624", Sum: 751.99},
		},
		{
			name:        "больше двух знаков после запятой",
			body:        `{"order":"2377225624","sum":751.005}`,
			wantErrText: "сумма списания должна быть положительным числом не более чем с двумя знаками после запятой",
			wantValue:   ValidatedWithdraw{Order: "2377225624"},
		},
		{
			name:        "хвостовые нули знаками не считаются",
			body:        `{"order":"2377225624","sum":751.000}`,
			wantErrText: "",
			wantValue:   ValidatedWithdraw{Order: "2377225624", Sum: 751},
		},
		{
			name:        "сумма не число",
			body:        `{"order":"2377225624","sum":"abc"}`,
			wantErrText: "сумма списания должна быть положительным числом не более чем с двумя знаками после запятой",
			wantValue:   ValidatedWithdraw{Order: "2377225624"},
		},
		{
			name:        "сумма не передана",
			body:        `{"order":"2377225624"}`,
			wantErrText: "сумма списания должна быть положительным числом не более чем с двумя знаками после запятой",
			wantValue:   ValidatedWithdraw{Order: "2377225624"},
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
