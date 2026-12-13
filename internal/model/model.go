package model

import "errors"

var ErrConflictLogin = errors.New("conflictLogin")
var ErrNoLoginUser = errors.New("noLoginUser")

var ErrConflictOrder = errors.New("conflictOrder")

var ErrDoneChannelClosed = errors.New("doneChannelClosed")
var ErrChannelFull = errors.New("channelFull")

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

type UserOrder struct {
	Number     string   `json:"number"`
	Status     string   `json:"status"`
	Accrual    *float64 `json:"accrual,omitempty"`
	UploadedAt string   `json:"uploaded_at"`
}
