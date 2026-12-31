package form

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

func Validate[T any](w http.ResponseWriter, rBody io.ReadCloser) (T, *FormError) {
	dec := json.NewDecoder(http.MaxBytesReader(w, rBody, 1024))
	defer rBody.Close()

	var valid T
	if err := dec.Decode(&valid); err != nil {
		if errors.Is(err, io.EOF) {
			return valid, &FormError{Text: "тело запроса пустое", Code: http.StatusBadRequest}
		}

		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return valid, &FormError{Text: "тело запроса слишком большое", Code: http.StatusRequestEntityTooLarge}
		}

		return valid, &FormError{Text: "не можем декодировать JSON тело запроса", Code: http.StatusBadRequest}
	}

	if dec.More() {
		return valid, &FormError{Text: "в теле запроса несколько значений", Code: http.StatusBadRequest}
	}

	return valid, nil
}
