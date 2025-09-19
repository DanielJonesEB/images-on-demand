package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"on-demand-container-registry/src/services"
)

type BlobHandler struct {
	registryService *services.RegistryService
}

var validDigestPattern = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)

func NewBlobHandler(registryService *services.RegistryService) *BlobHandler {
	return &BlobHandler{
		registryService: registryService,
	}
}

func (bh *BlobHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		bh.handleGetBlob(w, r)
	default:
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (bh *BlobHandler) handleGetBlob(w http.ResponseWriter, r *http.Request) {
	imageName, digest := bh.parseBlobPath(r.URL.Path)
	if imageName == "" || digest == "" {
		bh.writeError(w, "INVALID_PATH", "Invalid blob path", http.StatusBadRequest)
		return
	}

	if err := bh.validateDigest(digest); err != nil {
		bh.writeError(w, "DIGEST_INVALID", err.Error(), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	blobReader, err := bh.registryService.GetBlob(ctx, imageName, digest)

	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			bh.writeError(w, "BLOB_UNKNOWN", fmt.Sprintf("blob unknown: %s", digest), http.StatusNotFound)
			return
		}

		// Handle validation errors (invalid image names) as 404
		if strings.Contains(err.Error(), "validation failed") ||
		   strings.Contains(err.Error(), "unsupported distribution") ||
		   strings.Contains(err.Error(), "image name must contain") {
			bh.writeError(w, "NAME_INVALID", fmt.Sprintf("repository name not valid: %s", err.Error()), http.StatusNotFound)
			return
		}

		bh.writeError(w, "INTERNAL_ERROR", err.Error(), http.StatusInternalServerError)
		return
	}
	defer blobReader.Close()

	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Docker-Content-Digest", digest)
		w.WriteHeader(http.StatusOK)
		return
	}

	blob, err := io.ReadAll(blobReader)
	if err != nil {
		bh.writeError(w, "INTERNAL_ERROR", "Failed to read blob", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(blob)))
	w.Header().Set("Docker-Content-Digest", digest)
	w.WriteHeader(http.StatusOK)

	w.Write(blob)
}

func (bh *BlobHandler) parseBlobPath(path string) (imageName, digest string) {
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) < 4 || parts[0] != "v2" || parts[len(parts)-2] != "blobs" {
		return "", ""
	}

	nameParts := parts[1 : len(parts)-2]
	imageName = strings.Join(nameParts, "/")
	digest = parts[len(parts)-1]

	return imageName, digest
}

func (bh *BlobHandler) validateDigest(digest string) error {
	if !validDigestPattern.MatchString(digest) {
		if !strings.HasPrefix(digest, "sha256:") {
			return fmt.Errorf("digest must start with 'sha256:' for this registry")
		}
		if len(digest) != 71 {
			return fmt.Errorf("malformed digest: invalid length")
		}
		return fmt.Errorf("malformed digest: invalid format")
	}
	return nil
}

func (bh *BlobHandler) writeError(w http.ResponseWriter, code, message string, statusCode int) {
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