package router

import (
	"Server/internal/handler"
	"net/http"
)

func Register(mux *http.ServeMux, handler *handler.Handler) {
	HealthRegister(mux)
	AuthRegister(mux, handler)
}
