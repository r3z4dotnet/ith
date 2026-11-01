package http

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/gorilla/mux"
	"codeberg.org/r3z4/ith/internal/auth"
	"codeberg.org/r3z4/ith/internal/web"
	"codeberg.org/r3z4/ith/internal/web/templates"
)

func setupAPIRoutes(r *mux.Router) {
	r.HandleFunc("/api/login", auth.Login).Methods("GET")
	r.HandleFunc("/api/auth", auth.Auth).Methods("GET")
}

func setupPageRoutes(r *mux.Router) {
	r.PathPrefix("/static/").Handler(http.FileServer(http.FS(web.StaticFS)))

	r.Handle("/", templ.Handler(templates.Home())).Methods("GET")
}
