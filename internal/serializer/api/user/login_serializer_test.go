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

const cookieValue = "dc2ee267-d789-48dd-a52d-243be81729bb.8806668b94a375c80a66b53bf72261f2f4a8cfc85792407e7386bba937c73dd0"

func newTestCookie() *http.Cookie {
	return &http.Cookie{
		Name:     string(auth.CookieName),
		Value:    cookieValue,
		Path:     "/",
		MaxAge:   auth.CookieMaxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

func TestNewLoginSerializer(t *testing.T) {
	s := NewLoginSerializer()

	require.NotNil(t, s)
}

func TestLoginSerializer_Serialize(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
		cookie      string
	}
	tests := []struct {
		name string
		want want
	}{
		{
			name: "удачный логин",
			want: want{
				statusCode:  http.StatusOK,
				contentType: "text/plain; charset=utf-8",
				cookie:      "gophermart_cookie=" + cookieValue + "; Path=/; Max-Age=" + strconv.Itoa(auth.CookieMaxAge) + "; HttpOnly; SameSite=Lax",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewLoginSerializer()
			w := httptest.NewRecorder()

			s.Serialize(w, newTestCookie())

			assert.Equal(t, tt.want.statusCode, w.Code)
			assert.Equal(t, tt.want.contentType, w.Header().Get("Content-Type"))

			cookie := w.Header().Get("Set-Cookie")
			assert.Contains(t, cookie, tt.want.cookie)
		})
	}
}
