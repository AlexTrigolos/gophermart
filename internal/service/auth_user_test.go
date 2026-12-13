package service

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"testing"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	id       = "dc2ee267-d789-48dd-a52d-243be81729bb"
	signedID = id + ".8806668b94a375c80a66b53bf72261f2f4a8cfc85792407e7386bba937c73dd0"
)

type MockMigration struct{}

func (*MockMigration) RunMigrations(db *sql.DB) (*database.Driver, *migrate.Migrate, error) {
	return nil, nil, nil
}

type MockSigner struct{}

func (*MockSigner) Sign(value string) string {
	return signedID
}

type MockHasher Hasher

func (*MockHasher) Hash(password string) (string, error) {
	return "hashed_string", nil
}
func (*MockHasher) Compare(hashedPassword string, password string) error {
	return nil
}

type MockInvalidHasher struct{}

func (*MockInvalidHasher) Hash(password string) (string, error) {
	return "", errors.New("ошибка в Hash")
}
func (*MockInvalidHasher) Compare(hashedPassword string, password string) error {
	return errors.New("ошибка в Compare")
}

type MockDataBase struct{}

func (*MockDataBase) Register(ctx context.Context, id, login, hashed_password string) error {
	return nil
}
func (*MockDataBase) Login(ctx context.Context, login string) (*model.DBUser, error) {
	return &model.DBUser{ID: id, Login: "alex", Password: "qwerty123"}, nil
}

type MockInvalidDataBase struct{}

func (*MockInvalidDataBase) Register(ctx context.Context, id, login, hashed_password string) error {
	return errors.New("проблема в Register")
}
func (*MockInvalidDataBase) Login(ctx context.Context, login string) (*model.DBUser, error) {
	return &model.DBUser{}, errors.New("проблема в Login")
}

type MockInvalidLoginDataBase struct{}

func (*MockInvalidLoginDataBase) Register(ctx context.Context, id, login, hashed_password string) error {
	return model.ErrConflictLogin
}
func (*MockInvalidLoginDataBase) Login(ctx context.Context, login string) (*model.DBUser, error) {
	return &model.DBUser{}, model.ErrNoLoginUser
}

func TestNewAuthUser(t *testing.T) {
	database, _, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	mockMigration := MockMigration{}

	db, _, _, err := model.NewDB(database, &mockMigration)
	require.NoError(t, err)

	signer := auth.NewSigner("secret_key")

	t.Run("создать новый AuthUser", func(t *testing.T) {
		newAuthUser := NewAuthUser(db, signer)

		expectedAuthUser := &AuthUser{db: db, signer: signer}
		require.IsType(t, expectedAuthUser, newAuthUser)
		assert.Equal(t, expectedAuthUser.db, newAuthUser.db)
		assert.Equal(t, expectedAuthUser.signer, newAuthUser.signer)
		assert.Equal(t, &Hasher{}, newAuthUser.hasher)
	})
}

func TestAuthUser_RegisterUser(t *testing.T) {
	tests := []struct {
		name     string
		login    string
		password string
		hasher   IHasher
		db       DataBaseAuth
		want     *http.Cookie
		err      string
	}{
		{
			name:     "удачно",
			login:    "alex",
			password: "qwerty123",
			hasher:   &MockHasher{},
			db:       &MockDataBase{},
			want: &http.Cookie{
				Name:     string(auth.CookieName),
				Value:    signedID,
				Path:     "/",
				MaxAge:   auth.CookieMaxAge,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				Secure:   true,
			},
			err: "",
		},
		{
			name:     "ошибка хэшера",
			login:    "alex",
			password: "qwerty123",
			hasher:   &MockInvalidHasher{},
			db:       &MockDataBase{},
			want:     &http.Cookie{},
			err:      "ошибка в Hash",
		},
		{
			name:     "ошибка регистрации",
			login:    "alex",
			password: "qwerty123",
			hasher:   &MockHasher{},
			db:       &MockInvalidDataBase{},
			want:     &http.Cookie{},
			err:      "проблема в Register",
		},
		{
			name:     "ошибка регистрации совпали логины",
			login:    "alex",
			password: "qwerty123",
			hasher:   &MockHasher{},
			db:       &MockInvalidLoginDataBase{},
			want:     &http.Cookie{},
			err:      "conflictLogin",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authUser := AuthUser{db: tt.db, signer: &MockSigner{}, hasher: tt.hasher}

			cookie, err := authUser.RegisterUser(tt.login, tt.password)
			if tt.err == "" {
				require.NoError(t, err)
				assert.Equal(t, tt.want, cookie)
			} else {
				require.ErrorContains(t, err, tt.err)
			}
		})
	}
}

func TestAuthUser_LoginUser(t *testing.T) {
	tests := []struct {
		name     string
		login    string
		password string
		hasher   IHasher
		db       DataBaseAuth
		want     *http.Cookie
		err      string
	}{
		{
			name:     "удачно",
			login:    "alex",
			password: "qwerty123",
			hasher:   &MockHasher{},
			db:       &MockDataBase{},
			want: &http.Cookie{
				Name:     string(auth.CookieName),
				Value:    signedID,
				Path:     "/",
				MaxAge:   auth.CookieMaxAge,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				Secure:   true,
			},
			err: "",
		},
		{
			name:     "ошибка хэшера",
			login:    "alex",
			password: "qwerty123",
			hasher:   &MockInvalidHasher{},
			db:       &MockDataBase{},
			want:     &http.Cookie{},
			err:      "ошибка в Compare",
		},
		{
			name:     "ошибка логина",
			login:    "alex",
			password: "qwerty123",
			hasher:   &MockHasher{},
			db:       &MockInvalidDataBase{},
			want:     &http.Cookie{},
			err:      "проблема в Login",
		},
		{
			name:     "ошибка логина не нашли",
			login:    "alex",
			password: "qwerty123",
			hasher:   &MockHasher{},
			db:       &MockInvalidLoginDataBase{},
			want:     &http.Cookie{},
			err:      "noLoginUser",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authUser := AuthUser{db: tt.db, signer: &MockSigner{}, hasher: tt.hasher}

			cookie, err := authUser.LoginUser(tt.login, tt.password)
			if tt.err == "" {
				require.NoError(t, err)
				assert.Equal(t, tt.want, cookie)
			} else {
				require.ErrorContains(t, err, tt.err)
			}
		})
	}
}
