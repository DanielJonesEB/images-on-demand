package models

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ImageRequest represents a client's request for a container image
type ImageRequest struct {
	// Raw name as requested by client
	RawName string `json:"raw_name"`

	// Normalized name after processing
	NormalizedName string `json:"normalized_name"`

	// Parsed distribution (e.g., "alpine", "ubuntu")
	Distribution string `json:"distribution"`

	// Parsed packages in normalized order
	Packages []string `json:"packages"`

	// Tag (e.g., "latest", "v1.0")
	Tag string `json:"tag"`

	// Validation errors if any
	ValidationErrors []string `json:"validation_errors,omitempty"`

	// Timestamp when request was created
	CreatedAt time.Time `json:"created_at"`
}

// ImageRequestValidationRules defines validation constraints
type ImageRequestValidationRules struct {
	// Supported distributions
	SupportedDistributions []string

	// Maximum number of packages allowed
	MaxPackages int

	// Package name validation regex
	PackageNamePattern *regexp.Regexp

	// Distribution name validation regex
	DistributionNamePattern *regexp.Regexp
}

// DefaultValidationRules returns the default validation rules
func DefaultValidationRules() *ImageRequestValidationRules {
	return &ImageRequestValidationRules{
		SupportedDistributions: []string{"alpine", "ubuntu"},
		MaxPackages:           20,
		PackageNamePattern:    regexp.MustCompile(`^[a-z][a-z0-9\-]*[a-z0-9]$|^[a-z]$`),
		DistributionNamePattern: regexp.MustCompile(`^[a-z][a-z0-9\-]*[a-z0-9]$|^[a-z]$`),
	}
}

// NewImageRequest creates a new ImageRequest from a raw image name
func NewImageRequest(rawName, tag string) (*ImageRequest, error) {
	if rawName == "" {
		return nil, fmt.Errorf("image name cannot be empty")
	}

	if tag == "" {
		tag = "latest"
	}

	req := &ImageRequest{
		RawName:   rawName,
		Tag:       tag,
		CreatedAt: time.Now(),
	}

	// Parse and validate the image name
	if err := req.parseAndValidate(DefaultValidationRules()); err != nil {
		return nil, err
	}

	return req, nil
}

// parseAndValidate parses the raw name and validates according to rules
func (r *ImageRequest) parseAndValidate(rules *ImageRequestValidationRules) error {
	// Reset validation errors
	r.ValidationErrors = nil

	// Split by hyphens
	parts := strings.Split(r.RawName, "-")
	if len(parts) == 0 {
		r.addValidationError("image name cannot be empty")
		return fmt.Errorf("invalid image name: %s", r.RawName)
	}

	// First part is distribution
	r.Distribution = strings.ToLower(parts[0])

	// Validate distribution
	if !rules.DistributionNamePattern.MatchString(r.Distribution) {
		r.addValidationError("invalid distribution name format")
	}

	if !r.isDistributionSupported(rules.SupportedDistributions) {
		r.addValidationError(fmt.Sprintf("unsupported distribution: %s", r.Distribution))
	}

	// Remaining parts are packages
	if len(parts) > 1 {
		r.Packages = parts[1:]
	} else {
		r.Packages = []string{} // Distribution only
	}

	// Validate packages
	if len(r.Packages) > rules.MaxPackages {
		r.addValidationError(fmt.Sprintf("too many packages: %d (max: %d)", len(r.Packages), rules.MaxPackages))
	}

	validPackages := make([]string, 0, len(r.Packages))
	seenPackages := make(map[string]bool)

	for _, pkg := range r.Packages {
		pkg = strings.ToLower(strings.TrimSpace(pkg))

		// Skip empty packages
		if pkg == "" {
			continue
		}

		// Validate package name format
		if !rules.PackageNamePattern.MatchString(pkg) {
			r.addValidationError(fmt.Sprintf("invalid package name format: %s", pkg))
			continue
		}

		// Deduplicate packages
		if !seenPackages[pkg] {
			validPackages = append(validPackages, pkg)
			seenPackages[pkg] = true
		}
	}

	r.Packages = validPackages

	// Generate normalized name
	r.generateNormalizedName()

	// Return error if validation failed
	if len(r.ValidationErrors) > 0 {
		return fmt.Errorf("validation failed: %v", r.ValidationErrors)
	}

	return nil
}

// generateNormalizedName creates the normalized name by sorting packages
func (r *ImageRequest) generateNormalizedName() {
	// Sort packages alphabetically for normalization
	sortedPackages := make([]string, len(r.Packages))
	copy(sortedPackages, r.Packages)
	sort.Strings(sortedPackages)

	// Build normalized name
	if len(sortedPackages) == 0 {
		r.NormalizedName = r.Distribution
	} else {
		r.NormalizedName = r.Distribution + "-" + strings.Join(sortedPackages, "-")
	}
}

// addValidationError adds a validation error to the list
func (r *ImageRequest) addValidationError(err string) {
	r.ValidationErrors = append(r.ValidationErrors, err)
}

// isDistributionSupported checks if the distribution is in the supported list
func (r *ImageRequest) isDistributionSupported(supportedDistributions []string) bool {
	for _, supported := range supportedDistributions {
		if r.Distribution == supported {
			return true
		}
	}
	return false
}

// IsValid returns true if the request passed validation
func (r *ImageRequest) IsValid() bool {
	return len(r.ValidationErrors) == 0
}

// GetCacheKey returns a cache key for this request
func (r *ImageRequest) GetCacheKey() string {
	return fmt.Sprintf("%s:%s", r.NormalizedName, r.Tag)
}

// String returns a string representation of the request
func (r *ImageRequest) String() string {
	if r.RawName == r.NormalizedName {
		return fmt.Sprintf("%s:%s", r.RawName, r.Tag)
	}
	return fmt.Sprintf("%s:%s (normalized: %s:%s)", r.RawName, r.Tag, r.NormalizedName, r.Tag)
}