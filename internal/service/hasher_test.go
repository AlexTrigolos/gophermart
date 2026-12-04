package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestNewHasher(t *testing.T) {
	t.Run("создать новый Hasher", func(t *testing.T) {
		require.IsType(t, &Hasher{}, NewHasher())
	})
}

func TestHasher_Hash(t *testing.T) {
	hasher := Hasher{}

	t.Run("удачно", func(t *testing.T) {
		hashed, err := hasher.Hash("passwor")
		require.NoError(t, err)
		assert.Len(t, hashed, 60)
	})
}

func TestHasher_Compare(t *testing.T) {
	hasher := Hasher{}

	tests := []struct {
		name   string
		hashed string
		err    error
	}{
		{
			name:   "удачно",
			hashed: "$2a$10$NOBG.bFJgRpsOj6yMz6vyuapqLLSSNEA5nOxvV5Wtqun7MzL.Ruru",
			err:    nil,
		},
		{
			name:   "ошибочный пароль",
			hashed: "$2a$10$YbRFZsndlSSjJ9ub5KZJVuehIgyJ02QZvL9S.gbIsO3mUq6lPp0p.",
			err:    ErrNotValidPassword,
		},
		{
			name:   "не валидный хэш",
			hashed: "$2a$10$gbIsO3mUq6lPp0p.",
			err:    bcrypt.ErrHashTooShort,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := hasher.Compare(tt.hashed, "password")
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
