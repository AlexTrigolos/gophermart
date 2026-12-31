package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

type AuthString string

const CookieName AuthString = "gophermart_cookie"
const CookieMaxAge = 60 * 15

type Signer struct {
	key []byte
}

func NewSigner(secret string) *Signer {
	return &Signer{key: []byte(secret)}
}

func (s *Signer) Sign(value string) string {
	return s.SignAt(value, time.Now().Add(CookieMaxAge*time.Second))
}

func (s *Signer) SignAt(value string, expiresAt time.Time) string {
	payload := value + "." + strconv.FormatInt(expiresAt.Unix(), 10)

	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(payload))
	return payload + "." + hex.EncodeToString(m.Sum(nil))
}

func (s *Signer) Verify(signed string) (string, bool) {
	i := strings.LastIndex(signed, ".")
	if i <= 0 || i == len(signed)-1 {
		return "", false
	}
	payload, signature := signed[:i], signed[i+1:]

	signatureData, err := hex.DecodeString(signature)
	if err != nil {
		return "", false
	}

	h := hmac.New(sha256.New, s.key)
	h.Write([]byte(payload))
	sign := h.Sum(nil)

	if !hmac.Equal(sign, signatureData) {
		return "", false
	}

	value, expiresAt, ok := strings.Cut(payload, ".")
	if !ok || value == "" {
		return "", false
	}

	expires, err := strconv.ParseInt(expiresAt, 10, 64)
	if err != nil {
		return "", false
	}
	if time.Now().After(time.Unix(expires, 0)) {
		return "", false
	}

	return value, true
}

func (s *Signer) Value(signed string) string {
	i := strings.LastIndex(signed, ".")
	if i <= 0 || i == len(signed)-1 {
		return ""
	}

	value, _, ok := strings.Cut(signed[:i], ".")
	if !ok {
		return ""
	}
	return value
}
