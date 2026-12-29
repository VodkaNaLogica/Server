package repository

import "errors"

var (
	ErrEmailAlreadyExists    = errors.New("Email já cadastrado")
	ErrUsernameAlreadyExists = errors.New("Username já cadastrado")
	ErrUserNotFound          = errors.New("Usuario não encontrado")
)
