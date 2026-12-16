package form

import (
	"io"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/model"
)

func ValidateWithdraw(w http.ResponseWriter, rBody io.ReadCloser) (model.RequestWithdraw, *FormError) {
	reqWithdraw, formErr := Validate[model.RequestWithdraw](w, rBody)

	if formErr != nil {
		return reqWithdraw, formErr
	}

	if reqWithdraw.Order == "" {
		return reqWithdraw, &FormError{Text: "передан пустой номер заказа", Code: http.StatusBadRequest}
	}

	if reqWithdraw.Sum <= 0 {
		return reqWithdraw, &FormError{Text: "сумма списания должна быть больше нуля", Code: http.StatusBadRequest}
	}

	return reqWithdraw, nil
}
