package handlers

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"on-demand-container-registry/src/services"
)

type ManifestHandler struct {
	registryService *services.RegistryService
}

func NewManifestHandler(registryService *services.RegistryService) *ManifestHandler {
	return &ManifestHandler{
		registryService: registryService,
	}
}

func (mh *ManifestHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		mh.handleGetManifest(w, r)
	default:
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (mh *ManifestHandler) handleGetManifest(w http.ResponseWriter, r *http.Request) {
	imageName, reference := mh.parseManifestPath(r.URL.Path)
	if imageName == "" || reference == "" {
		mh.writeError(w, "INVALID_PATH", "Invalid manifest path", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	manifest, err := mh.registryService.GetManifest(ctx, imageName, reference)

	if err != nil {
		if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "no tags found") {
			mh.writeError(w, "MANIFEST_UNKNOWN", fmt.Sprintf("manifest unknown: %s", err.Error()), http.StatusNotFound)
			return
		}

		// Handle validation errors (invalid image names) as 404
		if strings.Contains(err.Error(), "validation failed") ||
		   strings.Contains(err.Error(), "unsupported distribution") ||
		   strings.Contains(err.Error(), "image name must contain") {
			mh.writeError(w, "NAME_INVALID", fmt.Sprintf("repository name not valid: %s", err.Error()), http.StatusNotFound)
			return
		}

		if strings.Contains(err.Error(), "build in progress") {
			w.Header().Set("Retry-After", "30")
			mh.writeError(w, "BUILD_IN_PROGRESS", "Image is being built, please retry", http.StatusAccepted)
			return
		}

		mh.writeError(w, "INTERNAL_ERROR", err.Error(), http.StatusInternalServerError)
		return
	}

	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		mh.writeError(w, "INTERNAL_ERROR", "Failed to serialize manifest", http.StatusInternalServerError)
		return
	}

	// Compute proper SHA256 digest of the manifest
	hash := sha256.Sum256(manifestBytes)
	digest := fmt.Sprintf("sha256:%x", hash)

	w.Header().Set("Content-Type", manifest.MediaType)
	w.Header().Set("Docker-Content-Digest", digest)

	if r.Method == http.MethodGet {
		w.Header().Set("Content-Length", strconv.Itoa(len(manifestBytes)))
		w.WriteHeader(http.StatusOK)
		w.Write(manifestBytes)
	} else {
		// HEAD request - set Content-Length to 0 and don't write body
		w.Header().Set("Content-Length", "0")
		w.WriteHeader(http.StatusOK)
	}
}

func (mh *ManifestHandler) parseManifestPath(path string) (imageName, reference string) {
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) < 4 || parts[0] != "v2" || parts[len(parts)-2] != "manifests" {
		return "", ""
	}

	nameParts := parts[1 : len(parts)-2]
	imageName = strings.Join(nameParts, "/")
	reference = parts[len(parts)-1]

	return imageName, reference
}

func (mh *ManifestHandler) writeError(w http.ResponseWriter, code, message string, statusCode int) {
	errorResponse := map[string]interface{}{
		"code":    code,
		"message": message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	json.NewEncoder(w).Encode(errorResponse)
}