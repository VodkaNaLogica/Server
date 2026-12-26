package service

import (
	"Server/internal/model"
	"Server/internal/repository"
	"Server/internal/validator"
	"Server/pkg/utils/password"
	"context"
	"strings"
)

type Service struct {
	repository *repository.Repository
}

func NewService(repository *repository.Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Register(ctx context.Context, input model.RegisterInput) error {
	CleanEmail, err := validator.ValidarEmail(input.Email)
	if err != nil {
		return err
	}

	CleanUsername, err := validator.ValidarUsername(input.Username)
	if err != nil {
		return err
	}

	if err := validator.ValidarSenha(input.Password); err != nil {
		return err
	}

	PasswordHash, err := password.HashPassword(input.Password)
	if err != nil {
		return err
	}

	user := model.CreateUserParams{
		Email:        CleanEmail,
		Username:     CleanUsername,
		PasswordHash: PasswordHash,
	}

	if err := s.repository.Create(ctx, user); err != nil {
		return err
	}

	return nil
}

func (s *Service) Login(ctx context.Context, input model.LoginInput) error {

	var CleanIdentifier string

	if strings.Contains(input.Identifier, "@") {
		result, err := validator.ValidarEmail(input.Identifier)
		if err != nil {
			return err
		}
		CleanIdentifier = result
	} else {
		result, err := validator.ValidarUsername(input.Identifier)
		if err != nil {
			return err
		}
		CleanIdentifier = result
	}

	if err := validator.ValidarSenha(input.Password); err != nil {
		return err
	}

	user := model.LoginInput{
		Identifier: CleanIdentifier,
		Password:   input.Password,
	}

	return nil
}

// func TokenLogin(input TokenLoginInput) {}
