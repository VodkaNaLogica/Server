package router

import (
	"Server/internal/handler"
	"net/http"
)

func HealthRegister(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", handler.Health)
}
