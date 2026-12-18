package validator

import (
	"Server/internal/types"
	"net"
	"net/mail"
	"regexp"
	"strings"
)

func validarEmail(email string) (string, error) {
	CleanEmail := strings.ToLower(strings.TrimSpace(email))

	if len(email) < 5 || len(email) > 254 {
		return "", ErrInvalidEmail
	}

	addr, err := mail.ParseAddress(CleanEmail)
	if err != nil || addr.Address != CleanEmail {
		return "", ErrInvalidEmail
	}

	parts := strings.Split(CleanEmail, "@")
	dominio := parts[1]

	if !strings.Contains(CleanEmail, ".") {
		return "", ErrInvalidEmail
	}

	mxRecords, err := net.LookupMX(dominio)
	if err != nil || len(mxRecords) == 0 {
		return "", ErrInvalidEmail
	}

	return CleanEmail, nil
}

func validarUsername(username string) (string, bool, error) {
	CleanUsername := strings.ToLower(strings.TrimSpace(username))

	UsernameCheck, err := regexp.Compile(`^[a-z0-9._]{3,25}$`)
	if err != nil {
		return "", false, err
	}

	return CleanUsername, UsernameCheck.MatchString(CleanUsername), nil
}

func validarSenha(password string) error {
	if len(password) < 8 || len(password) > 72 {
		return ErrInvalidPassword
	}
	return nil
}

func ValidarCadastro(input types.RegisterInput) (types.RegisterInput, error) {
	CleanEmail, err := validarEmail(input.Email)
	if err != nil {
		return types.RegisterInput{}, ErrInvalidEmail
	}

	CleanUsername, UsernameChecked, err := validarUsername(input.Username)
	if err != nil {
		return types.RegisterInput{}, err
	} else if !UsernameChecked {
		return types.RegisterInput{}, ErrInvalidUsername
	}

	if err := validarSenha(input.Password); err != nil {
		return types.RegisterInput{}, err
	}

	return types.RegisterInput{
		Email:    CleanEmail,
		Username: CleanUsername,
		Password: input.Password,
	}, nil
}

func ValidarLogin(input types.LoginInput) (types.LoginInput, error) {
	CleanEmail, err := validarEmail(input.Email)
	if err != nil {
		return types.LoginInput{}, ErrInvalidEmail
	}

	if err := validarSenha(input.Password); err != nil {
		return types.LoginInput{}, err
	}

	return types.LoginInput{
		Email:    CleanEmail,
		Password: input.Password,
	}, nil
}
