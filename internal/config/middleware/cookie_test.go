package middleware

import (
	"context"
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
		gotUserID = r.Context().Value(AuthKeyName).(string)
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

func TestGetUser(t *testing.T) {
	tests := []struct {
		name   string
		ctx    context.Context
		wantID string
		wantOK bool
	}{
		{
			name:   "пользователь есть в контексте",
			ctx:    context.WithValue(context.Background(), AuthKeyName, "user-1"),
			wantID: "user-1",
			wantOK: true,
		},
		{
			name:   "контекст без ключа — не паникует",
			ctx:    context.Background(),
			wantID: "",
			wantOK: false,
		},
		{
			name:   "значение не строка — не паникует",
			ctx:    context.WithValue(context.Background(), AuthKeyName, 42),
			wantID: "",
			wantOK: false,
		},
		{
			name:   "ключ из другого middleware не подходит",
			ctx:    context.WithValue(context.Background(), auth.CookieName, "user-1"),
			wantID: "",
			wantOK: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotID, gotOK := GetUser(tt.ctx)

			assert.Equal(t, tt.wantID, gotID)
			assert.Equal(t, tt.wantOK, gotOK)
		})
	}
}
