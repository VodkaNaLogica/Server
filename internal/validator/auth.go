package validator

import (
	"net"
	"net/mail"
	"regexp"
	"strings"
)

const (
	minPasswordBytes = 8
	maxPasswordBytes = 72
)

func ValidarEmail(email string) (string, error) {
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

func ValidarUsername(username string) (string, error) {
	CleanUsername := strings.TrimSpace(username)

	UsernameCheck, err := regexp.Compile(`^[A-Za-z0-9._]{3,25}$`)
	if err != nil {
		return "", err
	}

	if !UsernameCheck.MatchString(CleanUsername) {
		return "", ErrInvalidUsername
	}

	return CleanUsername, nil
}

func ValidarSenha(password string) error {
	if len(password) < minPasswordBytes || len(password) > maxPasswordBytes {
		return ErrInvalidPassword
	}
	return nil
}
