package serializer_api_user

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewRegisterSerializer(t *testing.T) {
	logger := zap.NewNop()

	s := NewRegisterSerializer(logger)

	require.NotNil(t, s)
	assert.Equal(t, logger, s.logger)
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
		{
			name: "при регистрации логин занят — 409",
			err:  model.ErrConflictLogin,
			want: want{
				statusCode:  http.StatusConflict,
				contentType: "text/plain; charset=utf-8",
				response:    "Conflict\n",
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
			s := NewRegisterSerializer(zap.NewNop())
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