package form

import (
	"io"
	"net/http"
	"strings"
)

func ValidateOrder(w http.ResponseWriter, rBody io.ReadCloser) (string, *FormError) {
	orderID, formErr := ValidateText(w, rBody)

	if formErr != nil {
		return "", formErr
	}

	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return "", &FormError{Text: "номер заказа пустой", Code: http.StatusBadRequest}
	}

	for i := 0; i < len(orderID); i++ {
		if orderID[i] < '0' || orderID[i] > '9' {
			return "", &FormError{Text: "номер заказа включает не только числа", Code: http.StatusUnprocessableEntity}
		}
	}

	return orderID, nil
}
