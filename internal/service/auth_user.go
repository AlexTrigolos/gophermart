package service

import (
	"context"
	"errors"
	"net/http"
	"time"
	"uuid"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
)

type DataBaseAuth interface {
	Register(ctx context.Context, id, login, hashed_password string) error
	Login(ctx context.Context, login string) (*model.DBUser, error)
}

type Signer interface {
	Sign(value string) string
}

type IHasher interface {
	Hash(password string) (string, error)
	Compare(hashedPassword string, password string) error
}

type AuthUser struct {
	db     DataBaseAuth
	signer Signer
	hasher IHasher
}

func NewAuthUser(db DataBaseAuth, signer Signer) *AuthUser {
	return &AuthUser{db: db, signer: signer, hasher: NewHasher()}
}

func (au *AuthUser) RegisterUser(login, password string) (*http.Cookie, error) {
	hashed, err := au.hasher.Hash(password)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	id := uuid.New().String()
	for range 3 {
		err = au.db.Register(ctx, id, login, string(hashed))

		if errors.Is(err, model.ErrConflictLogin) {
			return nil, err
		} else if err == nil {
			break
		}

		id = uuid.New().String()
	}
	if err != nil {
		return nil, err
	}

	cookie := &http.Cookie{
		Name:     string(auth.CookieName),
		Value:    au.signer.Sign(id),
		Path:     "/",
		MaxAge:   auth.CookieMaxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   true,
	}

	return cookie, nil
}

func (au *AuthUser) LoginUser(login, password string) (*http.Cookie, error) {
	var user *model.DBUser
	var err error

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	for range 3 {
		user, err = au.db.Login(ctx, login)
		if errors.Is(err, model.ErrNoLoginUser) {
			return nil, err
		} else if err == nil {
			break
		}
	}
	if err != nil {
		return nil, err
	}

	err = au.hasher.Compare(user.Password, password)
	if err != nil {
		return nil, err
	}

	cookie := &http.Cookie{
		Name:     string(auth.CookieName),
		Value:    au.signer.Sign(user.ID),
		Path:     "/",
		MaxAge:   auth.CookieMaxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   true,
	}

	return cookie, nil
}
