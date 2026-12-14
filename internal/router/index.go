package router

import "net/http"

func Register(mux *http.ServeMux) {
	registerHealth(mux)
	registerAuth(mux)
}
