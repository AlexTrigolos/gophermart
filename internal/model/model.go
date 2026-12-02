package model

import "errors"

var ErrConflictLogin = errors.New("conflictLogin")
var ErrNoLoginUser = errors.New("noLoginUser")

type User struct {
	ID       string
	Login    string
	Password string // bcrypt-хеш из БД
}
