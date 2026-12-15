package validator

import (
	"Server/internal/types"
	"regexp"
	"strings"
)

func validarEmail(email string) (bool, error) {
	CleanEmail := strings.ToLower(strings.TrimSpace(email))

	EmailCheck, err := regexp.Compile(`^[a-z]+$`)
	if err != nil {
		return false, err
	}

	return EmailCheck.MatchString(CleanEmail), nil
}

func validarUsername(username string) (bool, error) {
	return true, nil
}

func validarSenha(senha string) (bool, error) {
	return true, nil
}

func ValidarCadastro(input types.RegisterInput) (types.RegisterInput, error) {
	if emailChecked, err := validarEmail(input.Email); err != nil {
		return types.RegisterInput{}, err
	} else if !emailChecked {
		return types.RegisterInput{}, ErrInvalidEmail
	}

	if usernameChecked, err := validarUsername(input.Username); err != nil {
		return types.RegisterInput{}, err
	} else if !usernameChecked {
		return types.RegisterInput{}, ErrInvalidUsername
	}

	if passwordChecked, err := validarSenha(input.Password); err != nil {
		return types.RegisterInput{}, err
	} else if !passwordChecked {
		return types.RegisterInput{}, ErrInvalidPassword
	}

	return types.RegisterInput{
		Email:    strings.ToLower(strings.TrimSpace(input.Email)),
		Username: strings.TrimSpace(input.Username),
		Password: input.Password,
	}, nil
}

func ValidarLogin(input types.LoginInput) error {
	return nil
}
