package form

import (
	"io"
	"net/http"

	"github.com/AlexTrigolos/gophermart/internal/model"
)

func ValidateUser(w http.ResponseWriter, rBody io.ReadCloser) (model.RequestUser, *FormError) {
	reqUser, formErr := Validate[model.RequestUser](w, rBody)

	if formErr != nil {
		return reqUser, formErr
	}

	if reqUser.Login == "" {
		return reqUser, &FormError{Text: "переданный вами login пустой", Code: http.StatusBadRequest}
	}

	if len(reqUser.Login) > 255 {
		return reqUser, &FormError{Text: "переданный вами login слишком длинный", Code: http.StatusBadRequest}
	}

	if reqUser.Password == "" {
		return reqUser, &FormError{Text: "переданный вами password пустой", Code: http.StatusBadRequest}
	}

	if len(reqUser.Password) > 72 {
		return reqUser, &FormError{Text: "переданный вами password слишком длинный", Code: http.StatusBadRequest}
	}

	return reqUser, nil
}
