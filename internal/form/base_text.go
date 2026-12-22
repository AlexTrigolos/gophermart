package form

import (
	"errors"
	"io"
	"net/http"
)

func ValidateText(w http.ResponseWriter, rBody io.ReadCloser) (string, *FormError) {
	defer rBody.Close()

	body, err := io.ReadAll(http.MaxBytesReader(w, rBody, 1024))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return "", &FormError{Text: "тело запроса слишком большое", Code: http.StatusRequestEntityTooLarge}
		}
		return "", &FormError{Text: "не удалось прочитать тело запроса", Code: http.StatusBadRequest}
	}

	if len(body) == 0 {
		return "", &FormError{Text: "тело запроса пустое", Code: http.StatusBadRequest}
	}
	return string(body), nil
}
