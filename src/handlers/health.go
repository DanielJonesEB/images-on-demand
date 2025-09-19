package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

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
	case http.MethodGet, http.MethodHead:
		hh.handleHealthCheck(w, r)
	default:
		w.Header().Set("Allow", "GET, HEAD")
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

	if r.Method == http.MethodGet {
		// GET request - encode response and set content length
		responseBytes, err := json.Marshal(health)
		if err != nil {
			http.Error(w, "Failed to encode health response", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Length", strconv.Itoa(len(responseBytes)))
		if health.Status == "ok" {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		w.Write(responseBytes)
	} else {
		// HEAD request - set Content-Length to 0 and don't write body
		w.Header().Set("Content-Length", "0")
		if health.Status == "ok" {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}
}