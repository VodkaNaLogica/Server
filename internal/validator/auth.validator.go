package validator

import (
	"Server/internal/types"
	"regexp"
	"strings"
)

func validarEmail(email string) bool {
	CleanEmail := strings.ToLower(strings.TrimSpace(email))

	EmailCheck, err := regexp.Compile(`^[0-9]$`)
	if err != nil {
		return false
	}

	verify := EmailCheck.MatchString(CleanEmail)
	if !verify {
		return false
	}

	return true
}

func validarUsername(username string) error {
	return nil
}

func validarSenha() error {
	return nil
}

func ValidarCadastro(input types.RegisterInput) error {
	if emailChecked := validarEmail(input.Email); !emailChecked {
		return ErrInvalidEmail
	}

	return nil
}

func ValidarLogin(input types.LoginInput) error {
	return nil
}
