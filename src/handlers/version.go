package handlers

import (
	"net/http"
)

type VersionHandler struct{}

func NewVersionHandler() *VersionHandler {
	return &VersionHandler{}
}

func (vh *VersionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		vh.handleVersionCheck(w, r)
	default:
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (vh *VersionHandler) handleVersionCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Docker-Distribution-API-Version", "registry/2.0")

	if r.Method == http.MethodGet {
		body := []byte(`{"version": "2.0"}`)
		w.Header().Set("Content-Length", "20")
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	} else {
		// HEAD request - set Content-Length to 0 and don't write body
		w.Header().Set("Content-Length", "0")
		w.WriteHeader(http.StatusOK)
	}
}