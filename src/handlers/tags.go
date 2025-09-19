package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"on-demand-container-registry/src/services"
)

type TagsHandler struct {
	registryService *services.RegistryService
}

type TagsResponse struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

func NewTagsHandler(registryService *services.RegistryService) *TagsHandler {
	return &TagsHandler{
		registryService: registryService,
	}
}

func (th *TagsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		th.handleListTags(w, r)
	default:
		w.Header().Set("Allow", "GET")
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (th *TagsHandler) handleListTags(w http.ResponseWriter, r *http.Request) {
	imageName := th.parseTagsPath(r.URL.Path)
	if imageName == "" {
		th.writeError(w, "INVALID_PATH", "Invalid tags list path", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	tags, err := th.registryService.ListTags(ctx, imageName)

	if err != nil {
		if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "no tags found") ||
		   strings.Contains(err.Error(), "unsupported distribution") {
			th.writeError(w, "NAME_UNKNOWN", fmt.Sprintf("repository name not known: %s", imageName), http.StatusNotFound)
			return
		}

		// Handle validation errors (invalid image names) as 404
		if strings.Contains(err.Error(), "validation failed") ||
		   strings.Contains(err.Error(), "image name must contain") {
			th.writeError(w, "NAME_INVALID", fmt.Sprintf("repository name not valid: %s", err.Error()), http.StatusNotFound)
			return
		}

		th.writeError(w, "INTERNAL_ERROR", err.Error(), http.StatusInternalServerError)
		return
	}

	response := TagsResponse{
		Name: imageName,
		Tags: tags,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		th.writeError(w, "INTERNAL_ERROR", "Failed to encode response", http.StatusInternalServerError)
	}
}

func (th *TagsHandler) parseTagsPath(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) < 4 || parts[0] != "v2" || parts[len(parts)-2] != "tags" || parts[len(parts)-1] != "list" {
		return ""
	}

	nameParts := parts[1 : len(parts)-2]
	return strings.Join(nameParts, "/")
}

func (th *TagsHandler) writeError(w http.ResponseWriter, code, message string, statusCode int) {
	errorResponse := map[string]interface{}{
		"errors": []map[string]interface{}{
			{
				"code":    code,
				"message": message,
				"detail":  nil,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	json.NewEncoder(w).Encode(errorResponse)
}