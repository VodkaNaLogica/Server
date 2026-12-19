package router

import (
	"Server/internal/handler"
	"net/http"
)

func Register(mux *http.ServeMux, handler *handler.AuthHandler) {
	HealthRegister(mux)
	AuthRegister(mux, handler)
}
