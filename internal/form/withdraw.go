package form

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/AlexTrigolos/gophermart/internal/model"
)

type ValidatedWithdraw struct {
	Order string
	Sum   float64
}

const maxSumDecimals = 2

func ValidateWithdraw(w http.ResponseWriter, rBody io.ReadCloser) (ValidatedWithdraw, *FormError) {
	reqWithdraw, formErr := Validate[model.RequestWithdraw](w, rBody)

	if formErr != nil {
		return ValidatedWithdraw{Order: reqWithdraw.Order}, formErr
	}

	if reqWithdraw.Order == "" {
		return ValidatedWithdraw{Order: reqWithdraw.Order}, &FormError{Text: "передан пустой номер заказа", Code: http.StatusBadRequest}
	}

	sum, formErr := validateSum(reqWithdraw.Sum)
	if formErr != nil {
		return ValidatedWithdraw{Order: reqWithdraw.Order}, formErr
	}

	return ValidatedWithdraw{Order: reqWithdraw.Order, Sum: sum}, nil
}

func validateSum(raw json.RawMessage) (float64, *FormError) {
	invalid := &FormError{Text: "сумма списания должна быть положительным числом не более чем с двумя знаками после запятой", Code: http.StatusBadRequest}

	if len(raw) == 0 {
		return 0, invalid
	}

	// RawMessage сохраняет исходный текст: декодируем в строку для проверки знаков.
	var rawStr string
	if err := json.Unmarshal(raw, &rawStr); err == nil {
		// Если это была строка в JSON, проверяем её.
		return validateSumString(rawStr)
	}

	// Иначе это было число — берём его текстовое представление.
	rawStr = string(raw)
	return validateSumString(rawStr)
}

func validateSumString(raw string) (float64, *FormError) {
	invalid := &FormError{Text: "сумма списания должна быть положительным числом не более чем с двумя знаками после запятой", Code: http.StatusBadRequest}

	if raw == "" {
		return 0, invalid
	}

	_, fracPart, _ := strings.Cut(raw, ".")
	// Хвостовые нули точности не добавляют: 751.000 — то же, что 751.
	if len(strings.TrimRight(fracPart, "0")) > maxSumDecimals {
		return 0, invalid
	}

	sum, err := strconv.ParseFloat(raw, 64)
	if err != nil || sum <= 0 {
		return 0, invalid
	}

	return sum, nil
}
