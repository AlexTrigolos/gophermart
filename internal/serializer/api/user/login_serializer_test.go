package serializer_api_user

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/AlexTrigolos/gophermart/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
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
	logger := zap.NewNop()

	s := NewLoginSerializer(logger)

	require.NotNil(t, s)
	assert.Equal(t, logger, s.logger)
}

func TestLoginSerializer_Serialize(t *testing.T) {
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
			name: "удачный логин",
			want: want{
				statusCode:  http.StatusOK,
				contentType: "text/plain; charset=utf-8",
				cookie:      "gophermart_cookie=" + cookieValue + "; Path=/; Max-Age=" + strconv.Itoa(auth.CookieMaxAge) + "; HttpOnly; SameSite=Lax",
			},
		},
		{
			name: "при логине логин не найден — 401",
			err:  model.ErrNoLoginUser,
			want: want{
				statusCode:  http.StatusUnauthorized,
				contentType: "text/plain; charset=utf-8",
				response:    "Unauthorized\n",
			},
		},
		{
			name: "при логине пароль не совпадает — 401",
			err:  service.ErrNotValidPassword,
			want: want{
				statusCode:  http.StatusUnauthorized,
				contentType: "text/plain; charset=utf-8",
				response:    "Unauthorized\n",
			},
		},
		{
			name: "прочая ошибка — 500",
			err:  errors.New("boom"),
			want: want{
				statusCode:  http.StatusInternalServerError,
				contentType: "text/plain; charset=utf-8",
				response:    "Internal Server Error\n",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewLoginSerializer(zap.NewNop())
			w := httptest.NewRecorder()

			s.Serialize(w, newTestCookie(), tt.err)

			assert.Equal(t, tt.want.statusCode, w.Code)
			assert.Equal(t, tt.want.contentType, w.Header().Get("Content-Type"))
			assert.Equal(t, tt.want.response, w.Body.String())

			cookie := w.Header().Get("Set-Cookie")
			if tt.want.statusCode == http.StatusOK {
				assert.Contains(t, cookie, tt.want.cookie)
			} else {
				assert.Empty(t, cookie)
			}
		})
	}
}