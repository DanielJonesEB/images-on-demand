package contracts

import (
	"context"
	"io"
	"time"
)

// BackingRegistry defines the interface for interacting with backing container registries
type BackingRegistry interface {
	// CheckImageExists verifies if an image exists in the backing registry
	CheckImageExists(ctx context.Context, imageName, tag string) (bool, error)

	// GetManifest retrieves the OCI manifest for an image
	GetManifest(ctx context.Context, imageName, tag string) (*ImageManifest, error)

	// GetBlob retrieves blob content by digest
	GetBlob(ctx context.Context, imageName, digest string) (io.ReadCloser, error)

	// ListTags returns available tags for an image
	ListTags(ctx context.Context, imageName string) ([]string, error)

	// PushImage stores a built image in the backing registry
	PushImage(ctx context.Context, imageName, tag string, manifest *ImageManifest) error

	// GetRegistryInfo returns backing registry connection details
	GetRegistryInfo(ctx context.Context) (*RegistryInfo, error)
}

// BuildService defines the interface for external image building
type BuildService interface {
	// BuildImage creates a new container image with specified packages
	BuildImage(ctx context.Context, request *BuildRequest) (*BuildResult, error)

	// GetBuildStatus checks the status of an ongoing build
	GetBuildStatus(ctx context.Context, buildID string) (*BuildStatus, error)

	// CancelBuild cancels an in-progress build
	CancelBuild(ctx context.Context, buildID string) error
}

// ImageManifest represents an OCI image manifest
type ImageManifest struct {
	SchemaVersion int                 `json:"schemaVersion"`
	MediaType     string              `json:"mediaType"`
	Config        *ContentDescriptor  `json:"config"`
	Layers        []*ContentDescriptor `json:"layers"`
	Annotations   map[string]string   `json:"annotations,omitempty"`
}

// ContentDescriptor represents a content descriptor in OCI format
type ContentDescriptor struct {
	MediaType string `json:"mediaType"`
	Size      int64  `json:"size"`
	Digest    string `json:"digest"`
}

// BuildRequest represents a request to build a container image
type BuildRequest struct {
	ImageName    string            `json:"imageName"`
	Distribution string            `json:"distribution"`
	Packages     []string          `json:"packages"`
	Tag          string            `json:"tag"`
	Annotations  map[string]string `json:"annotations,omitempty"`
}

// BuildResult represents the result of a successful image build
type BuildResult struct {
	BuildID     string         `json:"buildId"`
	ImageName   string         `json:"imageName"`
	Tag         string         `json:"tag"`
	Digest      string         `json:"digest"`
	Manifest    *ImageManifest `json:"manifest"`
	BuildTime   time.Duration  `json:"buildTime"`
	ImageSize   int64          `json:"imageSize"`
}

// BuildStatus represents the current status of a build operation
type BuildStatus struct {
	BuildID     string        `json:"buildId"`
	Status      string        `json:"status"` // pending, running, completed, failed
	StartTime   time.Time     `json:"startTime"`
	EndTime     *time.Time    `json:"endTime,omitempty"`
	Progress    float64       `json:"progress"` // 0.0 to 1.0
	Message     string        `json:"message,omitempty"`
	ErrorReason string        `json:"errorReason,omitempty"`
}

// RegistryInfo provides information about the backing registry
type RegistryInfo struct {
	Type        string            `json:"type"`        // mock, docker, ghcr, etc.
	URL         string            `json:"url"`
	Namespace   string            `json:"namespace"`
	Connected   bool              `json:"connected"`
	Version     string            `json:"version,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// ImageNormalizer handles image name normalization
type ImageNormalizer interface {
	// Normalize converts an image name to its canonical form
	Normalize(imageName string) (*NormalizedImage, error)

	// Validate checks if an image name is valid
	Validate(imageName string) error
}

// NormalizedImage represents a processed image name
type NormalizedImage struct {
	Original     string   `json:"original"`
	Normalized   string   `json:"normalized"`
	Distribution string   `json:"distribution"`
	Packages     []string `json:"packages"`
}

// RequestCoordinator manages concurrent requests for the same image
type RequestCoordinator interface {
	// GetOrCreateBuild returns existing build or creates new one
	GetOrCreateBuild(ctx context.Context, imageName string, buildFn func() (*BuildResult, error)) (*BuildResult, error)

	// NotifyBuildComplete signals that a build has finished
	NotifyBuildComplete(imageName string, result *BuildResult, err error)

	// GetPendingRequests returns number of requests waiting for an image
	GetPendingRequests(imageName string) int
}