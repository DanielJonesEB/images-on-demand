package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/distribution/reference"
	"github.com/opencontainers/go-digest"
	"github.com/opencontainers/image-spec/specs-go/v1"
)

// GitHubContainerRegistry implements BackingRegistry interface for GitHub Container Registry
type GitHubContainerRegistry struct {
	baseURL    string
	namespace  string
	username   string
	token      string
	httpClient *http.Client
}

// NewGitHubContainerRegistry creates a new GitHub Container Registry client
func NewGitHubContainerRegistry(namespace, username, token string) *GitHubContainerRegistry {
	return &GitHubContainerRegistry{
		baseURL:   "https://ghcr.io",
		namespace: namespace,
		username:  username,
		token:     token,
		httpClient: &http.Client{
			Timeout: 45 * time.Second, // GHCR can be slower than Docker Hub
			Transport: &http.Transport{
				MaxIdleConns:        10,
				IdleConnTimeout:     30 * time.Second,
				DisableCompression:  false,
			},
		},
	}
}

// CheckImageExists verifies if an image exists in GitHub Container Registry
func (gcr *GitHubContainerRegistry) CheckImageExists(ctx context.Context, imageName, tag string) (bool, error) {
	fullName := gcr.getFullImageName(imageName)
	if tag == "" {
		tag = "latest"
	}

	manifestURL := fmt.Sprintf("%s/v2/%s/manifests/%s", gcr.baseURL, fullName, tag)

	req, err := http.NewRequestWithContext(ctx, "HEAD", manifestURL, nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}

	gcr.setAuth(req)
	req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json,application/vnd.oci.image.manifest.v1+json")

	resp, err := gcr.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to check image existence: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	case http.StatusUnauthorized:
		return false, fmt.Errorf("unauthorized access to GitHub Container Registry - check token permissions")
	case http.StatusForbidden:
		return false, fmt.Errorf("forbidden access to image %s - check namespace and permissions", fullName)
	default:
		body, _ := io.ReadAll(resp.Body)
		return false, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}
}

// GetManifest retrieves the OCI manifest for an image
func (gcr *GitHubContainerRegistry) GetManifest(ctx context.Context, imageName, tag string) (*ImageManifest, error) {
	fullName := gcr.getFullImageName(imageName)
	if tag == "" {
		tag = "latest"
	}

	manifestURL := fmt.Sprintf("%s/v2/%s/manifests/%s", gcr.baseURL, fullName, tag)

	req, err := http.NewRequestWithContext(ctx, "GET", manifestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	gcr.setAuth(req)
	req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json,application/vnd.oci.image.manifest.v1+json")

	resp, err := gcr.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get manifest: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("manifest not found for %s:%s", imageName, tag)
		}
		return nil, fmt.Errorf("failed to get manifest: status %d, body: %s", resp.StatusCode, string(body))
	}

	var ociManifest v1.Manifest
	if err := json.NewDecoder(resp.Body).Decode(&ociManifest); err != nil {
		return nil, fmt.Errorf("failed to decode manifest: %w", err)
	}

	// Convert OCI manifest to our internal format
	manifest := &ImageManifest{
		SchemaVersion: ociManifest.SchemaVersion,
		MediaType:     ociManifest.MediaType,
		Config: &ContentDescriptor{
			MediaType: ociManifest.Config.MediaType,
			Size:      ociManifest.Config.Size,
			Digest:    ociManifest.Config.Digest.String(),
		},
		Annotations: ociManifest.Annotations,
	}

	// Convert layers
	for _, layer := range ociManifest.Layers {
		manifest.Layers = append(manifest.Layers, &ContentDescriptor{
			MediaType: layer.MediaType,
			Size:      layer.Size,
			Digest:    layer.Digest.String(),
		})
	}

	return manifest, nil
}

// GetBlob retrieves blob content by digest
func (gcr *GitHubContainerRegistry) GetBlob(ctx context.Context, imageName, digestStr string) (io.ReadCloser, error) {
	fullName := gcr.getFullImageName(imageName)

	// Validate digest format
	if _, err := digest.Parse(digestStr); err != nil {
		return nil, fmt.Errorf("invalid digest format: %w", err)
	}

	blobURL := fmt.Sprintf("%s/v2/%s/blobs/%s", gcr.baseURL, fullName, digestStr)

	req, err := http.NewRequestWithContext(ctx, "GET", blobURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	gcr.setAuth(req)

	resp, err := gcr.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get blob: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("blob not found: %s", digestStr)
		}
		return nil, fmt.Errorf("failed to get blob: status %d", resp.StatusCode)
	}

	return resp.Body, nil
}

// ListTags returns available tags for an image
func (gcr *GitHubContainerRegistry) ListTags(ctx context.Context, imageName string) ([]string, error) {
	fullName := gcr.getFullImageName(imageName)

	tagsURL := fmt.Sprintf("%s/v2/%s/tags/list", gcr.baseURL, fullName)

	req, err := http.NewRequestWithContext(ctx, "GET", tagsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	gcr.setAuth(req)

	resp, err := gcr.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to list tags: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("no tags found for image: %s", imageName)
		}
		return nil, fmt.Errorf("failed to list tags: status %d, body: %s", resp.StatusCode, string(body))
	}

	var response struct {
		Name string   `json:"name"`
		Tags []string `json:"tags"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode tags response: %w", err)
	}

	if len(response.Tags) == 0 {
		return nil, fmt.Errorf("no tags found for image: %s", imageName)
	}

	return response.Tags, nil
}

// PushImage stores a built image in GitHub Container Registry
func (gcr *GitHubContainerRegistry) PushImage(ctx context.Context, imageName, tag string, manifest *ImageManifest) error {
	fullName := gcr.getFullImageName(imageName)
	if tag == "" {
		tag = "latest"
	}

	// Convert our internal manifest format to OCI format
	ociManifest := v1.Manifest{
		MediaType:   manifest.MediaType,
		Annotations: manifest.Annotations,
	}

	// Convert config descriptor
	if manifest.Config != nil {
		configDigest, err := digest.Parse(manifest.Config.Digest)
		if err != nil {
			return fmt.Errorf("invalid config digest: %w", err)
		}
		ociManifest.Config = v1.Descriptor{
			MediaType: manifest.Config.MediaType,
			Size:      manifest.Config.Size,
			Digest:    configDigest,
		}
	}

	// Convert layer descriptors
	for _, layer := range manifest.Layers {
		layerDigest, err := digest.Parse(layer.Digest)
		if err != nil {
			return fmt.Errorf("invalid layer digest: %w", err)
		}
		ociManifest.Layers = append(ociManifest.Layers, v1.Descriptor{
			MediaType: layer.MediaType,
			Size:      layer.Size,
			Digest:    layerDigest,
		})
	}

	// Marshal the manifest
	manifestBytes, err := json.Marshal(ociManifest)
	if err != nil {
		return fmt.Errorf("failed to marshal manifest: %w", err)
	}

	// Push the manifest
	manifestURL := fmt.Sprintf("%s/v2/%s/manifests/%s", gcr.baseURL, fullName, tag)

	req, err := http.NewRequestWithContext(ctx, "PUT", manifestURL, bytes.NewReader(manifestBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	gcr.setAuth(req)
	req.Header.Set("Content-Type", ociManifest.MediaType)

	resp, err := gcr.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to push manifest: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to push manifest: status %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetRegistryInfo returns GitHub Container Registry connection details
func (gcr *GitHubContainerRegistry) GetRegistryInfo(ctx context.Context) (*RegistryInfo, error) {
	// Test connectivity with a version check
	versionURL := fmt.Sprintf("%s/v2/", gcr.baseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", versionURL, nil)
	if err != nil {
		return &RegistryInfo{
			Type:      "ghcr",
			URL:       gcr.baseURL,
			Namespace: gcr.namespace,
			Connected: false,
		}, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := gcr.httpClient.Do(req)
	if err != nil {
		return &RegistryInfo{
			Type:      "ghcr",
			URL:       gcr.baseURL,
			Namespace: gcr.namespace,
			Connected: false,
		}, fmt.Errorf("failed to connect to GitHub Container Registry: %w", err)
	}
	defer resp.Body.Close()

	connected := resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusUnauthorized

	info := &RegistryInfo{
		Type:      "ghcr",
		URL:       gcr.baseURL,
		Namespace: gcr.namespace,
		Connected: connected,
		Metadata: map[string]string{
			"api_version": "v2",
			"provider":    "github",
		},
	}

	// GitHub Container Registry version information
	if version := resp.Header.Get("Docker-Distribution-API-Version"); version != "" {
		info.Version = version
		info.Metadata["distribution_version"] = version
	}

	// Add GitHub-specific metadata
	if gcr.username != "" {
		info.Metadata["username"] = gcr.username
	}

	return info, nil
}

// getFullImageName constructs the full image name for GitHub Container Registry
func (gcr *GitHubContainerRegistry) getFullImageName(imageName string) string {
	// GitHub Container Registry requires lowercase names
	imageName = strings.ToLower(imageName)

	if gcr.namespace != "" {
		// For GitHub Container Registry, the format is namespace/image
		return fmt.Sprintf("%s/%s", strings.ToLower(gcr.namespace), imageName)
	}
	return imageName
}

// setAuth sets GitHub token authentication for the request
func (gcr *GitHubContainerRegistry) setAuth(req *http.Request) {
	if gcr.token == "" {
		return // No authentication configured
	}

	// GitHub Container Registry uses Bearer token authentication
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", gcr.token))
}

// validateNamespace validates the GitHub namespace/organization
func (gcr *GitHubContainerRegistry) validateNamespace() error {
	if gcr.namespace == "" {
		return fmt.Errorf("namespace is required for GitHub Container Registry")
	}

	// GitHub usernames/organizations must be lowercase and follow specific rules
	namespace := strings.ToLower(gcr.namespace)
	if gcr.namespace != namespace {
		return fmt.Errorf("GitHub namespace must be lowercase: %s", namespace)
	}

	return nil
}

// validateReference validates a GitHub Container Registry image reference
func (gcr *GitHubContainerRegistry) validateReference(imageName, tag string) error {
	fullRef := fmt.Sprintf("ghcr.io/%s:%s", gcr.getFullImageName(imageName), tag)
	_, err := reference.ParseNormalizedNamed(fullRef)
	if err != nil {
		return fmt.Errorf("invalid GitHub Container Registry reference: %w", err)
	}
	return nil
}

// GetPackageURL returns the GitHub Packages URL for the image
func (gcr *GitHubContainerRegistry) GetPackageURL(imageName string) string {
	if gcr.namespace == "" {
		return ""
	}

	// Convert image name to GitHub package format
	packageName := strings.ToLower(imageName)

	// GitHub packages URL format
	return fmt.Sprintf("https://github.com/%s/pkgs/container/%s", gcr.namespace, packageName)
}

// GetTokenScopes returns the required GitHub token scopes for registry operations
func (gcr *GitHubContainerRegistry) GetTokenScopes() []string {
	return []string{
		"read:packages",  // Required for pulling images
		"write:packages", // Required for pushing images
		"delete:packages", // Optional: for deleting images
	}
}