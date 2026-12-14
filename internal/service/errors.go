package service

import "errors"

var (
	ErrEmailAlreadyExists    = errors.New("Email já cadastrado")
	ErrUsernameAlreadyExists = errors.New("Username já cadastrado")

	ErrInvalidEmail    = errors.New("Formato de email não suportado ou inválido")
	ErrInvalidUsername = errors.New("Formato de username inválido")
	ErrInvalidPassword = errors.New("Formato de senha inválido")

	InternalError = errors.New("Erro interno")

	ErrUserNotFound = errors.New("Usuario não encontrado")
)
