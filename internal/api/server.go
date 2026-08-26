package api

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-139/internal/service"
	"net/http"
)

func NewRouter(runtime *service.Runtime) http.Handler {
	router := chi.NewRouter()
	router.Get("/healthz", Health)
	router.Get("/api/operations", Operations(runtime))
	router.Get("/api/equipment", Equipment(runtime))
	router.Get("/api/interlocks", Interlocks(runtime))
	router.Get("/api/incidents", Incidents(runtime))
	router.Post("/api/operations", Command(runtime))
	return router
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(value)
}
