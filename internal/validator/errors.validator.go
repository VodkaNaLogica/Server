package validator

import "errors"

var (
	ErrInvalidEmail    = errors.New("Formato de email não suportado ou inválido")
	ErrInvalidUsername = errors.New("Formato de username inválido")
	ErrInvalidPassword = errors.New("Formato de senha inválido")
)
