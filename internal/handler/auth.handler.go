package handler

import (
	"Server/internal/model"
	"Server/internal/repository"
	"Server/internal/service"
	"Server/internal/validator"
	"Server/pkg/utils"
	"Server/pkg/utils/password"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type Handler struct {
	service *service.Service
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var input model.RegisterInput

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {

		if err := utils.JSONResponse(
			w,
			http.StatusBadRequest,
			map[string]string{
				"error":   "bad_request",
				"message": "Requisição inválida",
			},
		); err != nil {
			log.Printf("Erro ao escrever resposta JSON: %v", err)
		}

		return
	}

	if input.Email == "" ||
		input.Username == "" ||
		input.Password == "" {

		if err := utils.JSONResponse(
			w,
			http.StatusBadRequest,
			map[string]string{
				"error":   "bad_request",
				"message": "Requisição inválida",
			},
		); err != nil {
			log.Printf("Erro ao escrever resposta JSON: %v", err)
		}

		return
	}

	err = h.service.Register(ctx, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrEmailAlreadyExists):

			if err := utils.JSONResponse(
				w,
				http.StatusConflict,
				map[string]string{
					"error":   "conflict",
					"message": "Não foi possivel realizar o cadastro",
				},
			); err != nil {
				log.Printf("Erro ao escrever resposta JSON: %v", err)
			}

		case errors.Is(err, repository.ErrUsernameAlreadyExists):

			if err := utils.JSONResponse(
				w,
				http.StatusConflict,
				map[string]string{
					"error":   "conflict",
					"message": "Não foi possivel realizar o cadastro",
				},
			); err != nil {
				log.Printf("Erro ao escrever resposta JSON: %v", err)
			}

		case errors.Is(err, validator.ErrInvalidEmail):

			if err := utils.JSONResponse(
				w,
				http.StatusUnprocessableEntity,
				map[string]string{
					"error":   "invalid_email",
					"message": "Formato de email não suportado ou inválido",
				},
			); err != nil {
				log.Printf("Erro ao escrever resposta JSON: %v", err)
			}

		case errors.Is(err, validator.ErrInvalidUsername):

			if err := utils.JSONResponse(
				w,
				http.StatusUnprocessableEntity,
				map[string]string{
					"error":   "invalid_username",
					"message": "Username inválido",
				},
			); err != nil {
				log.Printf("Erro ao escrever resposta JSON: %v", err)
			}

		case errors.Is(err, validator.ErrInvalidPassword):

			if err := utils.JSONResponse(
				w,
				http.StatusUnprocessableEntity,
				map[string]string{
					"error":   "invalid_password",
					"message": "Senha inválida",
				},
			); err != nil {
				log.Printf("Erro ao escrever resposta JSON: %v", err)
			}

		default:

			if err := utils.JSONResponse(
				w,
				http.StatusInternalServerError,
				map[string]string{
					"error":   "internal_server_error",
					"message": "Erro interno do servidor",
				},
			); err != nil {
				log.Printf("Erro ao escrever resposta JSON: %v", err)
			}
		}

		return
	}

	if err := utils.JSONResponse(
		w,
		http.StatusCreated,
		map[string]string{
			"message": "Cadastro realizado com sucesso",
		},
	); err != nil {
		log.Printf("Erro ao escrever resposta JSON: %v", err)
	}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var input model.LoginInput

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {

		if err := utils.JSONResponse(
			w,
			http.StatusBadRequest,
			map[string]string{
				"error":   "bad_request",
				"message": "Requisição inválida",
			},
		); err != nil {
			log.Printf("Erro ao escrever resposta JSON: %v", err)
		}

		return
	}

	if input.Identifier == "" || input.Password == "" {

		if err := utils.JSONResponse(
			w,
			http.StatusBadRequest,
			map[string]string{
				"error":   "bad_request",
				"message": "Requisição inválida",
			},
		); err != nil {
			log.Printf("Erro ao escrever resposta JSON: %v", err)
		}

		return
	}

	var user *model.LoginOutput

	user, err = h.service.Login(ctx, input)
	if err != nil {
		switch {
		case errors.Is(err, password.ErrIncorrectPassword), errors.Is(err, repository.ErrUserNotFound):

			if err := utils.JSONResponse(
				w,
				http.StatusUnauthorized,
				map[string]string{
					"error":   "invalid_credentials",
					"message": "Credenciais inválidas",
				},
			); err != nil {
				log.Printf("Erro ao escrever resposta JSON: %v", err)
			}

		case errors.Is(err, validator.ErrInvalidEmail):

			if err := utils.JSONResponse(
				w,
				http.StatusUnprocessableEntity,
				map[string]string{
					"error":   "invalid_email",
					"message": "Formato de email não suportado ou inválido",
				},
			); err != nil {
				log.Printf("Erro ao escrever resposta JSON: %v", err)
			}

		case errors.Is(err, validator.ErrInvalidUsername):

			if err := utils.JSONResponse(
				w,
				http.StatusUnprocessableEntity,
				map[string]string{
					"error":   "invalid_username",
					"message": "Username inválido",
				},
			); err != nil {
				log.Printf("Erro ao escrever resposta JSON: %v", err)
			}

		case errors.Is(err, validator.ErrInvalidPassword):

			if err := utils.JSONResponse(
				w,
				http.StatusUnprocessableEntity,
				map[string]string{
					"error":   "invalid_password",
					"message": "Senha inválida",
				},
			); err != nil {
				log.Printf("Erro ao escrever resposta JSON: %v", err)
			}

		default:

			if err := utils.JSONResponse(
				w,
				http.StatusInternalServerError,
				map[string]string{
					"error":   "internal_server_error",
					"message": "Erro interno do servidor",
				},
			); err != nil {
				log.Printf("Erro ao escrever resposta JSON: %v", err)
			}
		}

		return
	}

	if err := utils.JSONResponse(w, http.StatusOK, user); err != nil {
		log.Printf("Erro ao escrever resposta JSON: %v", err)
	}
}

// func TokenLogin(w http.ResponseWriter, r *http.Request) {}
