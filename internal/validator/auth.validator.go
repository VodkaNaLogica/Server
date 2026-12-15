package validator

import (
	"Server/internal/types"
	"regexp"
	"strings"
)

func validarEmail(email string) (string, bool, error) {
	CleanEmail := strings.ToLower(strings.TrimSpace(email))

	EmailCheck, err := regexp.Compile(`^[a-z]+$`)
	if err != nil {
		return "", false, err
	}

	return CleanEmail, EmailCheck.MatchString(CleanEmail), nil
}

func validarUsername(username string) (string, bool, error) {
	CleanUsername := strings.TrimSpace(username)

	EmailCheck, err := regexp.Compile(`^[a-z]+$`)
	if err != nil {
		return "", false, err
	}

	return CleanUsername, EmailCheck.MatchString(CleanUsername), nil
}

func validarSenha(senha string) (bool, error) {
	EmailCheck, err := regexp.Compile(`^[a-z]+$`)
	if err != nil {
		return false, err
	}

	return EmailCheck.MatchString(senha), nil
}

func ValidarCadastro(input types.RegisterInput) (types.RegisterInput, error) {
	CleanEmail, EmailChecked, err := validarEmail(input.Email)
	if err != nil {
		return types.RegisterInput{}, err
	} else if !EmailChecked {
		return types.RegisterInput{}, ErrInvalidEmail
	}

	CleanUsername, UsernameChecked, err := validarUsername(input.Username)
	if err != nil {
		return types.RegisterInput{}, err
	} else if !UsernameChecked {
		return types.RegisterInput{}, ErrInvalidUsername
	}

	PasswordChecked, err := validarSenha(input.Password)
	if err != nil {
		return types.RegisterInput{}, err
	} else if !PasswordChecked {
		return types.RegisterInput{}, ErrInvalidPassword
	}

	return types.RegisterInput{
		Email:    CleanEmail,
		Username: CleanUsername,
		Password: input.Password,
	}, nil
}

func ValidarLogin(input types.LoginInput) error {
	return nil
}
