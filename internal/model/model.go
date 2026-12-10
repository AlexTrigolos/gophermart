package model

import "errors"

var ErrConflictLogin = errors.New("conflictLogin")
var ErrNoLoginUser = errors.New("noLoginUser")

type DBUser struct {
	ID       string
	Login    string
	Password string // bcrypt-хеш из БД
}

type RequestUser struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type UserBalance struct {
	Balance   float64 `json:"current"`
	Withdrawn float64 `json:"withdrawn"`
}
