package serializerapiuser

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRegisterSerializer(t *testing.T) {
	s := NewRegisterSerializer()

	require.NotNil(t, s)
}

func TestRegisterSerializer_Serialize(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
		response    string
		cookie      string
	}
	tests := []struct {
		name string
		err  error
		want want
	}{
		{
			name: "удачная регистрация",
			want: want{
				statusCode:  http.StatusOK,
				contentType: "text/plain; charset=utf-8",
				cookie:      "gophermart_cookie=" + cookieValue + "; Path=/; Max-Age=" + strconv.Itoa(auth.CookieMaxAge) + "; HttpOnly; SameSite=Lax",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewRegisterSerializer()
			w := httptest.NewRecorder()

			s.Serialize(w, newTestCookie())

			assert.Equal(t, tt.want.statusCode, w.Code)
			assert.Equal(t, tt.want.contentType, w.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, w.Body.String())

			cookie := w.Header().Get("Set-Cookie")
			assert.Contains(t, cookie, tt.want.cookie)
		})
	}
}
