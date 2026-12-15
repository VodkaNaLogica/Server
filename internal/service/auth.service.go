package service

import (
	"Server/internal/types"
	"Server/internal/validator"
)

func Register(input types.RegisterInput) error {
	input, err := validator.ValidarCadastro(input)
	if err != nil {
		return err
	}
	return nil
}

func Login(input types.LoginInput) error {
	return nil
}

// func TokenLogin(input TokenLoginInput) {}
