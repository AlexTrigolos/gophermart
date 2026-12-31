package service

import (
	"context"
	"net/http"
	"uuid"

	"github.com/AlexTrigolos/gophermart/internal/auth"
	"github.com/AlexTrigolos/gophermart/internal/model"
)

type DataBaseAuth interface {
	Register(ctx context.Context, id, login, hashedPassword string) error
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

func (au *AuthUser) RegisterUser(ctx context.Context, login, password string) (*http.Cookie, error) {
	hashed, err := au.hasher.Hash(password)
	if err != nil {
		return nil, err
	}

	id := uuid.New().String()
	err = au.db.Register(ctx, id, login, string(hashed))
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
	}

	return cookie, nil
}

func (au *AuthUser) LoginUser(ctx context.Context, login, password string) (*http.Cookie, error) {
	var user *model.DBUser
	var err error

	user, err = au.db.Login(ctx, login)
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
	}

	return cookie, nil
}
