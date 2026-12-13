package form

import (
	"io"
	"net/http"
	"strconv"
)

func ValidateOrder(w http.ResponseWriter, rBody io.ReadCloser) (int, *FormError) {
	orderID, formErr := ValidateText(w, rBody)

	if formErr != nil {
		return 0, formErr
	}

	id, err := strconv.Atoi(orderID)
	if err != nil {
		return 0, &FormError{Text: "номер заказа включает не только числа", Code: http.StatusBadRequest}
	}
	return id, nil
}
