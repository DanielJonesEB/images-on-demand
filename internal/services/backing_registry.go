package services

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"on-demand-container-registry/internal/models"
)

// BackingRegistry defines the interface for interacting with backing container registries
type BackingRegistry interface {
	// GetManifest retrieves a manifest for the given image reference
	GetManifest(ctx context.Context, imageRef ImageReference) (*Manifest, error)

	// GetBlob retrieves a blob by digest
	GetBlob(ctx context.Context, imageRef ImageReference, digest string) (io.ReadCloser, error)

	// HeadBlob checks if a blob exists and returns its metadata
	HeadBlob(ctx context.Context, imageRef ImageReference, digest string) (*BlobMetadata, error)

	// ListTags returns the list of tags for a repository
	ListTags(ctx context.Context, repository string) (*TagsList, error)

	// CheckImageExists checks if an image exists in the backing registry
	CheckImageExists(ctx context.Context, imageRef ImageReference) (bool, error)

	// HealthCheck performs a health check on the backing registry
	HealthCheck(ctx context.Context) (*RegistryHealth, error)

	// GetRegistryInfo returns information about the registry
	GetRegistryInfo() *RegistryInfo
}

// ImageReference represents a reference to a container image
type ImageReference struct {
	// Registry hostname (e.g., "docker.io", "ghcr.io")
	Registry string `json:"registry"`

	// Repository/namespace (e.g., "library/alpine", "myorg/myapp")
	Repository string `json:"repository"`

	// Tag or digest
	Tag string `json:"tag,omitempty"`

	// Digest (sha256:...)
	Digest string `json:"digest,omitempty"`
}

// Manifest represents a container image manifest
type Manifest struct {
	// Manifest content type
	MediaType string `json:"mediaType"`

	// Schema version
	SchemaVersion int `json:"schemaVersion"`

	// Manifest content as raw bytes
	Content []byte `json:"content"`

	// Manifest digest
	Digest string `json:"digest"`

	// Manifest size
	Size int64 `json:"size"`

	// Architecture
	Architecture string `json:"architecture,omitempty"`

	// Operating system
	OS string `json:"os,omitempty"`

	// Config descriptor
	Config *Descriptor `json:"config,omitempty"`

	// Layer descriptors
	Layers []*Descriptor `json:"layers,omitempty"`

	// Annotations
	Annotations map[string]string `json:"annotations,omitempty"`
}

// Descriptor represents a content descriptor
type Descriptor struct {
	// Media type of the referenced content
	MediaType string `json:"mediaType"`

	// Digest of the referenced content
	Digest string `json:"digest"`

	// Size of the referenced content
	Size int64 `json:"size"`

	// URLs to access the content
	URLs []string `json:"urls,omitempty"`

	// Annotations for the descriptor
	Annotations map[string]string `json:"annotations,omitempty"`
}

// BlobMetadata contains metadata about a blob
type BlobMetadata struct {
	// Blob digest
	Digest string `json:"digest"`

	// Blob size
	Size int64 `json:"size"`

	// Content type
	ContentType string `json:"content_type"`

	// Last modified time
	LastModified time.Time `json:"last_modified"`

	// Additional metadata
	Metadata map[string]string `json:"metadata,omitempty"`
}

// TagsList represents a list of tags for a repository
type TagsList struct {
	// Repository name
	Repository string `json:"name"`

	// List of tags
	Tags []string `json:"tags"`

	// Link header for pagination
	Link string `json:"link,omitempty"`
}

// RegistryHealth represents the health status of a registry
type RegistryHealth struct {
	// Whether the registry is healthy
	Healthy bool `json:"healthy"`

	// Status message
	Status string `json:"status"`

	// Response time for the health check
	ResponseTime time.Duration `json:"response_time"`

	// Last successful check time
	LastCheck time.Time `json:"last_check"`

	// Error message if unhealthy
	Error string `json:"error,omitempty"`

	// Additional details
	Details map[string]interface{} `json:"details,omitempty"`
}

// RegistryInfo contains information about a registry
type RegistryInfo struct {
	// Registry name
	Name string `json:"name"`

	// Registry type (docker, ghcr, ecr, etc.)
	Type string `json:"type"`

	// Registry URL
	URL string `json:"url"`

	// Registry version
	Version string `json:"version,omitempty"`

	// Supported API versions
	APIVersions []string `json:"api_versions,omitempty"`

	// Registry capabilities
	Capabilities []string `json:"capabilities,omitempty"`

	// Configuration
	Config *models.BackingRegistryConfig `json:"config,omitempty"`
}

// BackingRegistryError represents an error from a backing registry
type BackingRegistryError struct {
	// Registry name
	Registry string `json:"registry"`

	// Error code
	Code string `json:"code"`

	// Error message
	Message string `json:"message"`

	// HTTP status code (if applicable)
	StatusCode int `json:"status_code,omitempty"`

	// Underlying error
	Cause error `json:"-"`

	// Whether the error is retryable
	Retryable bool `json:"retryable"`

	// Error timestamp
	Timestamp time.Time `json:"timestamp"`
}

// Error implements the error interface
func (e *BackingRegistryError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("registry %s: %s (HTTP %d): %s", e.Registry, e.Code, e.StatusCode, e.Message)
	}
	return fmt.Sprintf("registry %s: %s: %s", e.Registry, e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *BackingRegistryError) Unwrap() error {
	return e.Cause
}

// NewBackingRegistryError creates a new BackingRegistryError
func NewBackingRegistryError(registry, code, message string, statusCode int, cause error, retryable bool) *BackingRegistryError {
	return &BackingRegistryError{
		Registry:   registry,
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Cause:      cause,
		Retryable:  retryable,
		Timestamp:  time.Now(),
	}
}

// String returns a string representation of the image reference
func (r *ImageReference) String() string {
	if r.Digest != "" {
		return fmt.Sprintf("%s/%s@%s", r.Registry, r.Repository, r.Digest)
	}
	return fmt.Sprintf("%s/%s:%s", r.Registry, r.Repository, r.Tag)
}

// GetTag returns the tag, defaulting to "latest" if empty
func (r *ImageReference) GetTag() string {
	if r.Tag == "" {
		return "latest"
	}
	return r.Tag
}

// GetReference returns the full reference string
func (r *ImageReference) GetReference() string {
	return r.String()
}

// IsDigestReference returns true if this is a digest reference
func (r *ImageReference) IsDigestReference() bool {
	return r.Digest != ""
}

// NewImageReference creates a new ImageReference
func NewImageReference(registry, repository, tag string) *ImageReference {
	if tag == "" {
		tag = "latest"
	}
	return &ImageReference{
		Registry:   registry,
		Repository: repository,
		Tag:        tag,
	}
}

// NewImageReferenceWithDigest creates a new ImageReference with a digest
func NewImageReferenceWithDigest(registry, repository, digest string) *ImageReference {
	return &ImageReference{
		Registry:   registry,
		Repository: repository,
		Digest:     digest,
	}
}

// GetContentType returns the content type for a manifest
func (m *Manifest) GetContentType() string {
	if m.MediaType != "" {
		return m.MediaType
	}
	// Default to Docker manifest v2
	return "application/vnd.docker.distribution.manifest.v2+json"
}

// IsOCI returns true if this is an OCI manifest
func (m *Manifest) IsOCI() bool {
	return strings.HasPrefix(m.MediaType, "application/vnd.oci.")
}

// IsDocker returns true if this is a Docker manifest
func (m *Manifest) IsDocker() bool {
	return strings.HasPrefix(m.MediaType, "application/vnd.docker.")
}

// GetTotalSize returns the total size of all layers plus config
func (m *Manifest) GetTotalSize() int64 {
	totalSize := m.Size
	if m.Config != nil {
		totalSize += m.Config.Size
	}
	for _, layer := range m.Layers {
		totalSize += layer.Size
	}
	return totalSize
}

// NewManifest creates a new Manifest
func NewManifest(mediaType string, content []byte) *Manifest {
	return &Manifest{
		MediaType:     mediaType,
		SchemaVersion: 2,
		Content:       content,
		Size:          int64(len(content)),
		Annotations:   make(map[string]string),
	}
}

// NewDescriptor creates a new Descriptor
func NewDescriptor(mediaType, digest string, size int64) *Descriptor {
	return &Descriptor{
		MediaType:   mediaType,
		Digest:      digest,
		Size:        size,
		Annotations: make(map[string]string),
	}
}

// IsRetryable returns true if the descriptor operation can be retried
func (d *Descriptor) IsRetryable() bool {
	// Generally, descriptor operations are retryable unless there's a client error
	return true
}

// GetURL returns the first URL if available
func (d *Descriptor) GetURL() string {
	if len(d.URLs) > 0 {
		return d.URLs[0]
	}
	return ""
}

// AddURL adds a URL to the descriptor
func (d *Descriptor) AddURL(url string) {
	d.URLs = append(d.URLs, url)
}

// SetAnnotation sets an annotation on the descriptor
func (d *Descriptor) SetAnnotation(key, value string) {
	if d.Annotations == nil {
		d.Annotations = make(map[string]string)
	}
	d.Annotations[key] = value
}

// GetAnnotation gets an annotation from the descriptor
func (d *Descriptor) GetAnnotation(key string) (string, bool) {
	if d.Annotations == nil {
		return "", false
	}
	value, exists := d.Annotations[key]
	return value, exists
}