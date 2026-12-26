package handler

import (
	"Server/internal/model"
	"Server/internal/repository"
	"Server/internal/service"
	"Server/internal/validator"
	"Server/pkg/utils/password"
	"encoding/json"
	"errors"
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
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	err = h.service.Register(ctx, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrEmailAlreadyExists):
			http.Error(w, "Email já cadastrado", http.StatusConflict)

		case errors.Is(err, repository.ErrUsernameAlreadyExists):
			http.Error(w, "Username já cadastrado", http.StatusConflict)

		case errors.Is(err, validator.ErrInvalidEmail):
			http.Error(w, "Formato de email não suportado ou inválido", http.StatusUnprocessableEntity)

		case errors.Is(err, validator.ErrInvalidUsername):
			http.Error(w, "Formato de username inválido", http.StatusUnprocessableEntity)

		case errors.Is(err, validator.ErrInvalidPassword):
			http.Error(w, "Formato de senha inválido", http.StatusUnprocessableEntity)

		default:
			http.Error(w, "Erro interno", http.StatusInternalServerError)

		}

		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Cadastro realizado com sucesso"))
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var input model.LoginInput

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	err = h.service.Login(ctx, input)
	if err != nil {
		switch {
		case errors.Is(err, password.ErrIncorrectPassword):
			http.Error(w, "Usuário ou senha incorreto", http.StatusUnauthorized)

		default:
			http.Error(w, "Erro interno", http.StatusInternalServerError)

		}

		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Cadastro realizado com sucesso"))
}

// func TokenLogin(w http.ResponseWriter, r *http.Request) {}
