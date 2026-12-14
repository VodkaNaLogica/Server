package router

import (
	"Server/internal/handler"
	"net/http"
)

func registerHealth(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", handler.Health)
}
