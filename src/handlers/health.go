package handlers

import (
	"encoding/json"
	"net/http"

	"on-demand-container-registry/src/services"
)

type HealthHandler struct {
	registryService *services.RegistryService
}

func NewHealthHandler(registryService *services.RegistryService) *HealthHandler {
	return &HealthHandler{
		registryService: registryService,
	}
}

func (hh *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		hh.handleHealthCheck(w, r)
	default:
		w.Header().Set("Allow", "GET")
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (hh *HealthHandler) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	health, err := hh.registryService.GetHealth(ctx)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if health.Status == "healthy" {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	if err := json.NewEncoder(w).Encode(health); err != nil {
		http.Error(w, "Failed to encode health response", http.StatusInternalServerError)
	}
}