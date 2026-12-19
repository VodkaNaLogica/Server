package service

import (
	"Server/internal/model"
	"Server/internal/repository"
	"Server/internal/validator"
	"Server/pkg/utils"
	"context"
)

type AuthService struct {
	repository *repository.AuthRepository
}

func NewAuthService(repository *repository.AuthRepository) *AuthService {
	return &AuthService{repository: repository}
}

func (s *AuthService) Register(ctx context.Context, input model.RegisterInput) error {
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

	PasswordHash, err := utils.GenerateHash(input.Password)
	if err != nil {
		return err
	}

	user := model.CreateUserParams{
		Email:        CleanEmail,
		Username:     CleanUsername,
		PasswordHash: PasswordHash,
	}

	if err := s.repository.FindByEmail(ctx, user.PasswordHash); err != nil {

	}

	// if err := s.repository.FindByUsername(); err != nil {

	// }

	if err := s.repository.Create(ctx, user); err != nil {
		return err
	}

	return nil
}

func (s *AuthService) Login(ctx context.Context, input model.LoginInput) error {
	CleanEmail, err := validator.ValidarEmail(input.Email)
	if err != nil {
		return err
	}

	if err := validator.ValidarSenha(input.Password); err != nil {
		return err
	}

	input = model.LoginInput{
		Email:    CleanEmail,
		Password: input.Password,
	}

	return nil
}

// func TokenLogin(input TokenLoginInput) {}
