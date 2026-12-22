package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const cookieSecret = "secret_key"

func TestNewSignedCookie(t *testing.T) {
	signer := auth.NewSigner("secret_key")
	logger := zap.NewNop()

	t.Run("создать новый SignedCookie", func(t *testing.T) {
		newSignedCookie := NewSignedCookie(signer, logger)

		expectedSignedCookie := &SignedCookie{signer: signer, logger: logger}
		assert.Equal(t, expectedSignedCookie, newSignedCookie)
	})
}

func TestSignedCookie_SignedCookieMiddleware(t *testing.T) {
	signer := auth.NewSigner(cookieSecret)
	signedCookie := NewSignedCookie(signer, zap.NewNop())

	var gotUserID string
	handler := signedCookie.SignedCookieMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserID = r.Context().Value(auth.CookieName).(string)
		w.WriteHeader(http.StatusOK)
	}))
	srv := httptest.NewServer(handler)
	defer srv.Close()

	badCookie := "notAValidSignedValue"
	validCookie := signer.Sign("valid_user_cookie")

	tests := []struct {
		name          string
		requestCookie string
		statusCode    int
	}{
		{
			name:          "есть полностью валидный куки",
			requestCookie: string(auth.CookieName) + "=" + validCookie,
			statusCode:    http.StatusOK,
		},
		{
			name:          "нет куки",
			requestCookie: "",
			statusCode:    http.StatusUnauthorized,
		},
		{
			name:          "есть куки без верной проверки",
			requestCookie: string(auth.CookieName) + "=" + badCookie,
			statusCode:    http.StatusUnauthorized,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotUserID = ""

			r := httptest.NewRequest("GET", srv.URL, nil)
			r.RequestURI = ""
			r.Header.Set("Cookie", tt.requestCookie)

			resp, err := http.DefaultClient.Do(r)
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, tt.statusCode, resp.StatusCode)

			if tt.name == "есть полностью валидный куки" {
				assert.Equal(t, "valid_user_cookie", gotUserID)
			}
		})
	}
}
