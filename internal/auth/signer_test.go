package auth

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	Secret = "abc"
	UserID = "new_user_id"
)

func TestNewSigner(t *testing.T) {
	t.Run("удачно создал подпись", func(t *testing.T) {
		got := NewSigner(Secret)
		expectedSigner := &Signer{key: []byte(Secret)}
		assert.Equal(t, expectedSigner, got)
	})
}

func TestSigner_Sign(t *testing.T) {
	t.Run("удачно подписали: значение, срок и подпись", func(t *testing.T) {
		s := NewSigner(Secret)

		before := time.Now().Unix()
		signed := s.Sign(UserID)
		after := time.Now().Unix()

		parts := split3(signed)
		require.Len(t, parts, 3, "подпись состоит из значения, срока и подписи")
		assert.Equal(t, UserID, parts[0])

		expires, err := strconv.ParseInt(parts[1], 10, 64)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, expires, before+CookieMaxAge)
		assert.LessOrEqual(t, expires, after+CookieMaxAge)
	})
}

func TestSigner_Verify(t *testing.T) {
	s := NewSigner(Secret)

	future := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)

	validSigned := s.SignAt(UserID, future)
	expiredSigned := s.SignAt(UserID, past)

	tests := []struct {
		name   string
		signed string
		want   string
		wantOK bool
	}{
		{
			name:   "удачно проверили подпись и срок не истёк",
			signed: validSigned,
			want:   UserID,
			wantOK: true,
		},
		{
			name:   "срок истёк",
			signed: expiredSigned,
			want:   "",
			wantOK: false,
		},
		{
			name:   "нет значения",
			signed: ".1234567890.e2636077506729a8f61aff2441332e40e844a8ad44489efd80210ea6d1f51088",
			want:   "",
			wantOK: false,
		},
		{
			name:   "ошибка в подписи",
			signed: "new_user_id.1234567890.e2636077506729a8f61aff2441332e40e844a8ad44489efd80210ea6d1f51088",
			want:   "",
			wantOK: false,
		},
		{
			name:   "срок подменён — подпись не сходится",
			signed: s.SignAt(UserID, future) + "00",
			want:   "",
			wantOK: false,
		},
		{
			name:   "значение подменено — подпись не сходится",
			signed: strings.Replace(validSigned, UserID, "other_user_id", 1),
			want:   "",
			wantOK: false,
		},
		{
			name:   "срок не число",
			signed: "new_user_id.not_a_number.e2636077506729a8f61aff2441332e40e844a8ad44489efd80210ea6d1f51088",
			want:   "",
			wantOK: false,
		},
		{
			name:   "старый формат без срока отклоняется",
			signed: "new_user_id.c257a6475d17f21450bbf1302b873c7122496716da1dbb0b87da8aa5aaa6d8a0",
			want:   "",
			wantOK: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := s.Verify(tt.signed)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantOK, ok)
		})
	}
}

func TestSigner_Value(t *testing.T) {
	s := NewSigner(Secret)

	future := time.Now().Add(time.Hour)

	tests := []struct {
		name   string
		signed string
		want   string
	}{
		{
			name:   "удачно получили значение",
			signed: s.SignAt(UserID, future),
			want:   UserID,
		},
		{
			name:   "нет значения",
			signed: ".1234567890.e2636077506729a8f61aff2441332e40e844a8ad44489efd80210ea6d1f51088",
			want:   "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := s.Value(tt.signed)
			assert.Equal(t, tt.want, got)
		})
	}
}

// split3 разбивает подпись на три части по последней и предпоследней точкам.
func split3(signed string) []string {
	i := strings.LastIndex(signed, ".")
	if i <= 0 {
		return nil
	}
	payload := signed[:i]
	j := strings.LastIndex(payload, ".")
	if j <= 0 {
		return []string{payload, signed[i+1:]}
	}
	return []string{payload[:j], payload[j+1:], signed[i+1:]}
}
