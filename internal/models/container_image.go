package models

import (
	"encoding/json"
	"fmt"
	"regexp"
	"time"
)

// ContainerImage represents a container image with its metadata
type ContainerImage struct {
	// Unique identifier for the image
	ID string `json:"id"`

	// Normalized name (distribution-package1-package2)
	Name string `json:"name"`

	// Image tag (e.g., "latest", "v1.0")
	Tag string `json:"tag"`

	// Full reference (name:tag)
	Reference string `json:"reference"`

	// SHA256 digest of the manifest
	Digest string `json:"digest"`

	// Image size in bytes
	Size int64 `json:"size"`

	// Architecture (e.g., "amd64", "arm64")
	Architecture string `json:"architecture"`

	// Operating system (e.g., "linux")
	OS string `json:"os"`

	// Manifest content type
	MediaType string `json:"media_type"`

	// Raw manifest content (JSON)
	ManifestContent []byte `json:"manifest_content"`

	// Configuration digest
	ConfigDigest string `json:"config_digest"`

	// Layer digests
	LayerDigests []string `json:"layer_digests"`

	// Build information
	BuildInfo *BuildInfo `json:"build_info,omitempty"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Source registry information
	SourceRegistry string `json:"source_registry"`
	SourceRepository string `json:"source_repository"`

	// Labels and annotations
	Labels map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

// BuildInfo contains information about how the image was built
type BuildInfo struct {
	// Build ID
	BuildID string `json:"build_id"`

	// Build method (e.g., "on-demand", "prebuild")
	BuildMethod string `json:"build_method"`

	// Build start time
	BuildStartTime time.Time `json:"build_start_time"`

	// Build completion time
	BuildCompletionTime time.Time `json:"build_completion_time"`

	// Build duration
	BuildDuration time.Duration `json:"build_duration"`

	// Builder information
	Builder string `json:"builder"`

	// Build logs reference
	BuildLogsURL string `json:"build_logs_url,omitempty"`

	// Build success flag
	BuildSuccess bool `json:"build_success"`

	// Build error message if failed
	BuildError string `json:"build_error,omitempty"`
}

// ImageValidationRules defines validation constraints for container images
type ImageValidationRules struct {
	// Valid digest pattern (SHA256)
	DigestPattern *regexp.Regexp

	// Valid media types
	ValidMediaTypes []string

	// Maximum manifest size
	MaxManifestSize int64

	// Valid architectures
	ValidArchitectures []string

	// Valid operating systems
	ValidOperatingSystems []string
}

// DefaultImageValidationRules returns default validation rules
func DefaultImageValidationRules() *ImageValidationRules {
	return &ImageValidationRules{
		DigestPattern: regexp.MustCompile(`^sha256:[a-f0-9]{64}$`),
		ValidMediaTypes: []string{
			"application/vnd.docker.distribution.manifest.v2+json",
			"application/vnd.oci.image.manifest.v1+json",
		},
		MaxManifestSize: 1024 * 1024, // 1MB
		ValidArchitectures: []string{
			"amd64", "arm64", "arm", "386", "ppc64le", "s390x",
		},
		ValidOperatingSystems: []string{
			"linux", "windows", "darwin",
		},
	}
}

// NewContainerImage creates a new ContainerImage
func NewContainerImage(name, tag string) *ContainerImage {
	now := time.Now()

	if tag == "" {
		tag = "latest"
	}

	return &ContainerImage{
		ID:           generateImageID(name, tag),
		Name:         name,
		Tag:          tag,
		Reference:    fmt.Sprintf("%s:%s", name, tag),
		Architecture: "amd64", // Default
		OS:           "linux", // Default
		Labels:       make(map[string]string),
		Annotations:  make(map[string]string),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// generateImageID creates a unique ID for the image
func generateImageID(name, tag string) string {
	return fmt.Sprintf("%s:%s", name, tag)
}

// Validate validates the container image according to rules
func (c *ContainerImage) Validate(rules *ImageValidationRules) error {
	var errors []string

	// Validate digest format
	if c.Digest != "" && !rules.DigestPattern.MatchString(c.Digest) {
		errors = append(errors, fmt.Sprintf("invalid digest format: %s", c.Digest))
	}

	// Validate media type
	if c.MediaType != "" {
		valid := false
		for _, validType := range rules.ValidMediaTypes {
			if c.MediaType == validType {
				valid = true
				break
			}
		}
		if !valid {
			errors = append(errors, fmt.Sprintf("invalid media type: %s", c.MediaType))
		}
	}

	// Validate manifest size
	if c.ManifestContent != nil && int64(len(c.ManifestContent)) > rules.MaxManifestSize {
		errors = append(errors, fmt.Sprintf("manifest too large: %d bytes (max: %d)", len(c.ManifestContent), rules.MaxManifestSize))
	}

	// Validate architecture
	if c.Architecture != "" {
		valid := false
		for _, validArch := range rules.ValidArchitectures {
			if c.Architecture == validArch {
				valid = true
				break
			}
		}
		if !valid {
			errors = append(errors, fmt.Sprintf("invalid architecture: %s", c.Architecture))
		}
	}

	// Validate OS
	if c.OS != "" {
		valid := false
		for _, validOS := range rules.ValidOperatingSystems {
			if c.OS == validOS {
				valid = true
				break
			}
		}
		if !valid {
			errors = append(errors, fmt.Sprintf("invalid operating system: %s", c.OS))
		}
	}

	// Validate manifest content is valid JSON if present
	if c.ManifestContent != nil {
		var temp interface{}
		if err := json.Unmarshal(c.ManifestContent, &temp); err != nil {
			errors = append(errors, fmt.Sprintf("invalid manifest JSON: %v", err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("validation failed: %v", errors)
	}

	return nil
}

// SetManifest sets the manifest content and updates related fields
func (c *ContainerImage) SetManifest(manifestContent []byte, mediaType string) error {
	c.ManifestContent = manifestContent
	c.MediaType = mediaType
	c.UpdatedAt = time.Now()

	// Parse manifest to extract metadata
	return c.parseManifest()
}

// parseManifest extracts metadata from the manifest content
func (c *ContainerImage) parseManifest() error {
	if c.ManifestContent == nil {
		return nil
	}

	var manifest map[string]interface{}
	if err := json.Unmarshal(c.ManifestContent, &manifest); err != nil {
		return fmt.Errorf("failed to parse manifest: %v", err)
	}

	// Extract config digest
	if config, ok := manifest["config"].(map[string]interface{}); ok {
		if digest, ok := config["digest"].(string); ok {
			c.ConfigDigest = digest
		}
		if size, ok := config["size"].(float64); ok {
			c.Size += int64(size)
		}
	}

	// Extract layer digests
	if layers, ok := manifest["layers"].([]interface{}); ok {
		c.LayerDigests = make([]string, 0, len(layers))
		for _, layer := range layers {
			if layerMap, ok := layer.(map[string]interface{}); ok {
				if digest, ok := layerMap["digest"].(string); ok {
					c.LayerDigests = append(c.LayerDigests, digest)
				}
				if size, ok := layerMap["size"].(float64); ok {
					c.Size += int64(size)
				}
			}
		}
	}

	return nil
}

// SetBuildInfo sets the build information for the image
func (c *ContainerImage) SetBuildInfo(buildInfo *BuildInfo) {
	c.BuildInfo = buildInfo
	c.UpdatedAt = time.Now()
}

// IsBuilt returns true if the image has been successfully built
func (c *ContainerImage) IsBuilt() bool {
	return c.BuildInfo != nil && c.BuildInfo.BuildSuccess && c.Digest != ""
}

// IsBuilding returns true if the image is currently being built
func (c *ContainerImage) IsBuilding() bool {
	return c.BuildInfo != nil &&
		   !c.BuildInfo.BuildCompletionTime.IsZero() == false &&
		   !c.BuildInfo.BuildStartTime.IsZero()
}

// GetCacheKey returns a cache key for this image
func (c *ContainerImage) GetCacheKey() string {
	return c.Reference
}

// SetLabel sets a label on the image
func (c *ContainerImage) SetLabel(key, value string) {
	if c.Labels == nil {
		c.Labels = make(map[string]string)
	}
	c.Labels[key] = value
	c.UpdatedAt = time.Now()
}

// SetAnnotation sets an annotation on the image
func (c *ContainerImage) SetAnnotation(key, value string) {
	if c.Annotations == nil {
		c.Annotations = make(map[string]string)
	}
	c.Annotations[key] = value
	c.UpdatedAt = time.Now()
}

// String returns a string representation of the image
func (c *ContainerImage) String() string {
	if c.Digest != "" {
		return fmt.Sprintf("%s@%s", c.Reference, c.Digest)
	}
	return c.Reference
}