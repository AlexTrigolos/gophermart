package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func Test_loggingResponseWriter_Write(t *testing.T) {
	t.Run("нормальная строка", func(t *testing.T) {
		r := loggingResponseWriter{ResponseWriter: httptest.NewRecorder()}
		_, gotErr := r.Write([]byte("abc"))
		require.NoError(t, gotErr)
		assert.Equal(t, 3, r.size)
	})
}

func Test_loggingResponseWriter_WriteHeader(t *testing.T) {
	t.Run("удачный код", func(t *testing.T) {
		r := loggingResponseWriter{ResponseWriter: httptest.NewRecorder()}
		r.WriteHeader(http.StatusOK)
		assert.Equal(t, http.StatusOK, r.status)
	})
}

func TestLoggerMiddleware(t *testing.T) {
	t.Run("удачный лог", func(t *testing.T) {
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`Server started :)`))
		})
		logger := zap.NewExample()
		srv := httptest.NewServer(LoggerMiddleware(logger)(handler))
		defer srv.Close()

		req := resty.New().R()
		req.Method = http.MethodGet
		req.URL = srv.URL

		_, err := req.Send()
		require.NoError(t, err)
	})
}
