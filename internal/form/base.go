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
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return valid, &FormError{Text: "тело запроса слишком большое", Code: http.StatusRequestEntityTooLarge}
		}

		_, err := io.ReadAll(rBody)

		if err != nil {
			return valid, &FormError{Text: "не удалось прочитать тело запроса", Code: http.StatusBadRequest}
		}

		return valid, &FormError{Text: "не можем декодировать JSON тело запроса", Code: http.StatusBadRequest}
	}

	return valid, nil
}
