package handler

import (
	"Server/internal/repository"
	"Server/internal/service"
	"Server/internal/types"
	"Server/internal/validator"
	"encoding/json"
	"errors"
	"net/http"
)

func Register(w http.ResponseWriter, r *http.Request) {
	var input types.RegisterInput

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	err = service.Register(input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrUserNotFound):
			http.Error(w, "Usuario não encontrado", http.StatusNotFound)

		case errors.Is(err, repository.ErrEmailAlreadyExists):
			http.Error(w, "Email já cadastrado", http.StatusConflict)

		case errors.Is(err, repository.ErrUsernameAlreadyExists):
			http.Error(w, "Username já cadastrado", http.StatusConflict)

		case errors.Is(err, validator.ErrInvalidEmail):
			http.Error(w, "Formato de email não suportado ou inválido", http.StatusBadRequest)

		case errors.Is(err, validator.ErrInvalidUsername):
			http.Error(w, "Formato de username inválido", http.StatusBadRequest)

		case errors.Is(err, validator.ErrInvalidPassword):
			http.Error(w, "Formato de senha inválido", http.StatusBadRequest)

		case errors.Is(err, service.InternalError):
			http.Error(w, "Erro interno", http.StatusInternalServerError)

		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Cadastro realizado com sucesso"))
}

func Login(w http.ResponseWriter, r *http.Request) {
	var input types.LoginInput

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	err = service.Login(input)
	if err != nil {

		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Cadastro realizado com sucesso"))
}

// func TokenLogin(w http.ResponseWriter, r *http.Request) {}
