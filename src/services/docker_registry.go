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

// DockerRegistry implements BackingRegistry interface for Docker Registry v2 API
type DockerRegistry struct {
	baseURL    string
	namespace  string
	username   string
	password   string
	httpClient *http.Client
	authToken  string
	tokenExp   time.Time
}

// NewDockerRegistry creates a new Docker registry client
func NewDockerRegistry(baseURL, namespace, username, password string) *DockerRegistry {
	return &DockerRegistry{
		baseURL:   strings.TrimSuffix(baseURL, "/"),
		namespace: namespace,
		username:  username,
		password:  password,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				IdleConnTimeout:     30 * time.Second,
				DisableCompression:  false,
			},
		},
	}
}

// CheckImageExists verifies if an image exists in the Docker registry
func (dr *DockerRegistry) CheckImageExists(ctx context.Context, imageName, tag string) (bool, error) {
	fullName := dr.getFullImageName(imageName)
	if tag == "" {
		tag = "latest"
	}

	// Try to get the manifest - if it exists, the image exists
	manifestURL := fmt.Sprintf("%s/v2/%s/manifests/%s", dr.baseURL, fullName, tag)

	req, err := http.NewRequestWithContext(ctx, "HEAD", manifestURL, nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}

	if err := dr.setAuth(ctx, req, fullName); err != nil {
		return false, fmt.Errorf("failed to set auth: %w", err)
	}

	// Set proper Accept headers for manifest check
	req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json,application/vnd.oci.image.manifest.v1+json")

	resp, err := dr.httpClient.Do(req)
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
		return false, fmt.Errorf("unauthorized access to registry")
	default:
		return false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
}

// GetManifest retrieves the OCI manifest for an image
func (dr *DockerRegistry) GetManifest(ctx context.Context, imageName, tag string) (*ImageManifest, error) {
	fullName := dr.getFullImageName(imageName)
	if tag == "" {
		tag = "latest"
	}

	manifestURL := fmt.Sprintf("%s/v2/%s/manifests/%s", dr.baseURL, fullName, tag)

	req, err := http.NewRequestWithContext(ctx, "GET", manifestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if err := dr.setAuth(ctx, req, fullName); err != nil {
		return nil, fmt.Errorf("failed to set auth: %w", err)
	}

	// Set Accept headers for different manifest types
	req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json,application/vnd.oci.image.manifest.v1+json")

	resp, err := dr.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get manifest: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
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
func (dr *DockerRegistry) GetBlob(ctx context.Context, imageName, digestStr string) (io.ReadCloser, error) {
	fullName := dr.getFullImageName(imageName)

	// Validate digest format
	if _, err := digest.Parse(digestStr); err != nil {
		return nil, fmt.Errorf("invalid digest format: %w", err)
	}

	blobURL := fmt.Sprintf("%s/v2/%s/blobs/%s", dr.baseURL, fullName, digestStr)

	req, err := http.NewRequestWithContext(ctx, "GET", blobURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if err := dr.setAuth(ctx, req, fullName); err != nil {
		return nil, fmt.Errorf("failed to set auth: %w", err)
	}

	resp, err := dr.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get blob: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("failed to get blob: status %d", resp.StatusCode)
	}

	return resp.Body, nil
}

// ListTags returns available tags for an image
func (dr *DockerRegistry) ListTags(ctx context.Context, imageName string) ([]string, error) {
	fullName := dr.getFullImageName(imageName)

	tagsURL := fmt.Sprintf("%s/v2/%s/tags/list", dr.baseURL, fullName)

	req, err := http.NewRequestWithContext(ctx, "GET", tagsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if err := dr.setAuth(ctx, req, fullName); err != nil {
		return nil, fmt.Errorf("failed to set auth: %w", err)
	}

	resp, err := dr.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to list tags: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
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

// PushImage stores a built image in the Docker registry
func (dr *DockerRegistry) PushImage(ctx context.Context, imageName, tag string, manifest *ImageManifest) error {
	fullName := dr.getFullImageName(imageName)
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
	manifestURL := fmt.Sprintf("%s/v2/%s/manifests/%s", dr.baseURL, fullName, tag)

	req, err := http.NewRequestWithContext(ctx, "PUT", manifestURL, bytes.NewReader(manifestBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	if err := dr.setAuth(ctx, req, fullName); err != nil {
		return fmt.Errorf("failed to set auth: %w", err)
	}

	req.Header.Set("Content-Type", ociManifest.MediaType)

	resp, err := dr.httpClient.Do(req)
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

// GetRegistryInfo returns Docker registry connection details
func (dr *DockerRegistry) GetRegistryInfo(ctx context.Context) (*RegistryInfo, error) {
	// Test connectivity with a version check
	versionURL := fmt.Sprintf("%s/v2/", dr.baseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", versionURL, nil)
	if err != nil {
		return &RegistryInfo{
			Type:      "docker",
			URL:       dr.baseURL,
			Namespace: dr.namespace,
			Connected: false,
		}, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := dr.httpClient.Do(req)
	if err != nil {
		return &RegistryInfo{
			Type:      "docker",
			URL:       dr.baseURL,
			Namespace: dr.namespace,
			Connected: false,
		}, fmt.Errorf("failed to connect to registry: %w", err)
	}
	defer resp.Body.Close()

	connected := resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusUnauthorized

	info := &RegistryInfo{
		Type:      "docker",
		URL:       dr.baseURL,
		Namespace: dr.namespace,
		Connected: connected,
		Metadata: map[string]string{
			"api_version": "v2",
		},
	}

	// Try to get version from response headers
	if version := resp.Header.Get("Docker-Distribution-API-Version"); version != "" {
		info.Version = version
		info.Metadata["distribution_version"] = version
	}

	return info, nil
}

// getFullImageName constructs the full image name with namespace
func (dr *DockerRegistry) getFullImageName(imageName string) string {
	if dr.namespace != "" {
		return fmt.Sprintf("%s/%s", dr.namespace, imageName)
	}
	return imageName
}

// setAuth sets authentication for the request
func (dr *DockerRegistry) setAuth(ctx context.Context, req *http.Request, imageName string) error {
	if dr.username == "" || dr.password == "" {
		return nil // No authentication configured
	}

	// Use basic auth for now
	// In a production system, you might want to implement token-based auth
	req.SetBasicAuth(dr.username, dr.password)

	return nil
}

// validateReference validates a Docker image reference
func (dr *DockerRegistry) validateReference(imageName, tag string) error {
	fullRef := fmt.Sprintf("%s:%s", dr.getFullImageName(imageName), tag)
	_, err := reference.ParseNormalizedNamed(fullRef)
	if err != nil {
		return fmt.Errorf("invalid image reference: %w", err)
	}
	return nil
}