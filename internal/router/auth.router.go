package router

import (
	"Server/internal/handler"
	"net/http"
)

func registerAuth(mux *http.ServeMux) {
	mux.HandleFunc("POST /auth/register", handler.Register)
	mux.HandleFunc("POST /auth/login", handler.Login)
	// mux.HandleFunc("POST /auth/login", handler.TokenLogin)
}
