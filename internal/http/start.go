package http

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func Start() error {
	r := mux.NewRouter()

	// Set up routes
	setupAPIRoutes(r)
	setupPageRoutes(r)

	// Getting port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Serving routes
	slog.Info("App successfully started", "port", ":"+port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		return fmt.Errorf("serving http routes: %w", err)
	}

	return nil
}
