package services

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"on-demand-container-registry/internal/models"
)

// ImageNormalizer defines the interface for normalizing image names
type ImageNormalizer interface {
	// NormalizeImageName normalizes an image name according to the rules
	NormalizeImageName(imageName string) (*NormalizedImage, error)

	// ValidateImageName validates an image name format
	ValidateImageName(imageName string) error

	// ParseImageName parses an image name into its components
	ParseImageName(imageName string) (*ParsedImageName, error)

	// GetNormalizationRules returns the current normalization rules
	GetNormalizationRules() *NormalizationRules
}

// NormalizedImage represents a normalized image name with metadata
type NormalizedImage struct {
	// Original image name as requested
	OriginalName string `json:"original_name"`

	// Normalized image name
	NormalizedName string `json:"normalized_name"`

	// Distribution name (e.g., "alpine", "ubuntu")
	Distribution string `json:"distribution"`

	// Packages in normalized order
	Packages []string `json:"packages"`

	// Whether normalization was applied
	WasNormalized bool `json:"was_normalized"`

	// Normalization steps applied
	NormalizationSteps []string `json:"normalization_steps,omitempty"`

	// Cache key for this image
	CacheKey string `json:"cache_key"`
}

// ParsedImageName represents the parsed components of an image name
type ParsedImageName struct {
	// Full original name
	FullName string `json:"full_name"`

	// Distribution (first component)
	Distribution string `json:"distribution"`

	// Package list (remaining components)
	Packages []string `json:"packages"`

	// Validation errors
	ValidationErrors []string `json:"validation_errors,omitempty"`
}

// NormalizationRules defines the rules for image name normalization
type NormalizationRules struct {
	// Supported distributions
	SupportedDistributions []string `json:"supported_distributions"`

	// Maximum number of packages
	MaxPackages int `json:"max_packages"`

	// Package name validation pattern
	PackageNamePattern *regexp.Regexp `json:"-"`

	// Distribution name validation pattern
	DistributionNamePattern *regexp.Regexp `json:"-"`

	// Whether to sort packages alphabetically
	SortPackages bool `json:"sort_packages"`

	// Whether to deduplicate packages
	DeduplicatePackages bool `json:"deduplicate_packages"`

	// Whether to convert to lowercase
	ForceLowercase bool `json:"force_lowercase"`

	// Prohibited package names
	ProhibitedPackages []string `json:"prohibited_packages"`

	// Package aliases (maps alternative names to canonical names)
	PackageAliases map[string]string `json:"package_aliases,omitempty"`

	// Distribution aliases
	DistributionAliases map[string]string `json:"distribution_aliases,omitempty"`
}

// NormalizationError represents an error during normalization
type NormalizationError struct {
	// Original image name
	ImageName string `json:"image_name"`

	// Error code
	Code string `json:"code"`

	// Error message
	Message string `json:"message"`

	// Validation errors
	ValidationErrors []string `json:"validation_errors,omitempty"`

	// Suggested fixes
	SuggestedFixes []string `json:"suggested_fixes,omitempty"`
}

// Error implements the error interface
func (e *NormalizationError) Error() string {
	return fmt.Sprintf("normalization error for '%s': %s: %s", e.ImageName, e.Code, e.Message)
}

// DefaultImageNormalizer implements the ImageNormalizer interface
type DefaultImageNormalizer struct {
	rules *NormalizationRules
}

// NewDefaultImageNormalizer creates a new DefaultImageNormalizer
func NewDefaultImageNormalizer() *DefaultImageNormalizer {
	return &DefaultImageNormalizer{
		rules: GetDefaultNormalizationRules(),
	}
}

// NewImageNormalizerWithRules creates a new DefaultImageNormalizer with custom rules
func NewImageNormalizerWithRules(rules *NormalizationRules) *DefaultImageNormalizer {
	return &DefaultImageNormalizer{
		rules: rules,
	}
}

// GetDefaultNormalizationRules returns the default normalization rules
func GetDefaultNormalizationRules() *NormalizationRules {
	return &NormalizationRules{
		SupportedDistributions: []string{"alpine", "ubuntu"},
		MaxPackages:           20,
		PackageNamePattern:    regexp.MustCompile(`^[a-z][a-z0-9\-]*[a-z0-9]$|^[a-z]$`),
		DistributionNamePattern: regexp.MustCompile(`^[a-z][a-z0-9\-]*[a-z0-9]$|^[a-z]$`),
		SortPackages:          true,
		DeduplicatePackages:   true,
		ForceLowercase:        true,
		ProhibitedPackages: []string{
			"root", "admin", "system", "kernel", "init",
		},
		PackageAliases: map[string]string{
			"py":     "python",
			"py3":    "python3",
			"nodejs": "node",
			"golang": "go",
		},
		DistributionAliases: map[string]string{
			"alp": "alpine",
			"ubu": "ubuntu",
		},
	}
}

// NormalizeImageName normalizes an image name according to the rules
func (n *DefaultImageNormalizer) NormalizeImageName(imageName string) (*NormalizedImage, error) {
	if imageName == "" {
		return nil, &NormalizationError{
			ImageName: imageName,
			Code:      "EMPTY_NAME",
			Message:   "image name cannot be empty",
		}
	}

	// Parse the image name
	parsed, err := n.ParseImageName(imageName)
	if err != nil {
		return nil, err
	}

	// Start with the parsed components
	normalized := &NormalizedImage{
		OriginalName:       imageName,
		Distribution:       parsed.Distribution,
		Packages:           make([]string, len(parsed.Packages)),
		NormalizationSteps: make([]string, 0),
	}

	copy(normalized.Packages, parsed.Packages)

	// Apply normalization steps
	n.applyDistributionAliases(normalized)
	n.applyPackageAliases(normalized)
	n.applyLowercase(normalized)
	n.deduplicatePackages(normalized)
	n.sortPackages(normalized)

	// Generate the normalized name
	if len(normalized.Packages) == 0 {
		normalized.NormalizedName = normalized.Distribution
	} else {
		normalized.NormalizedName = normalized.Distribution + "-" + strings.Join(normalized.Packages, "-")
	}

	// Check if normalization was applied
	normalized.WasNormalized = normalized.OriginalName != normalized.NormalizedName

	// Generate cache key
	normalized.CacheKey = normalized.NormalizedName

	return normalized, nil
}

// ValidateImageName validates an image name format
func (n *DefaultImageNormalizer) ValidateImageName(imageName string) error {
	parsed, err := n.ParseImageName(imageName)
	if err != nil {
		return err
	}

	if len(parsed.ValidationErrors) > 0 {
		return &NormalizationError{
			ImageName:        imageName,
			Code:             "VALIDATION_ERROR",
			Message:          "image name validation failed",
			ValidationErrors: parsed.ValidationErrors,
		}
	}

	return nil
}

// ParseImageName parses an image name into its components
func (n *DefaultImageNormalizer) ParseImageName(imageName string) (*ParsedImageName, error) {
	parsed := &ParsedImageName{
		FullName:         imageName,
		ValidationErrors: make([]string, 0),
	}

	// Basic validation
	if imageName == "" {
		parsed.ValidationErrors = append(parsed.ValidationErrors, "image name cannot be empty")
		return parsed, &NormalizationError{
			ImageName:        imageName,
			Code:             "EMPTY_NAME",
			Message:          "image name cannot be empty",
			ValidationErrors: parsed.ValidationErrors,
		}
	}

	// Check for invalid characters
	if strings.Contains(imageName, " ") {
		parsed.ValidationErrors = append(parsed.ValidationErrors, "image name cannot contain spaces")
	}

	if strings.Contains(imageName, "_") {
		parsed.ValidationErrors = append(parsed.ValidationErrors, "image name cannot contain underscores")
	}

	if strings.Contains(imageName, "..") {
		parsed.ValidationErrors = append(parsed.ValidationErrors, "image name cannot contain double dots")
	}

	if strings.Contains(imageName, "--") {
		parsed.ValidationErrors = append(parsed.ValidationErrors, "image name cannot contain double hyphens")
	}

	// Split by hyphens
	parts := strings.Split(imageName, "-")
	if len(parts) == 0 {
		parsed.ValidationErrors = append(parsed.ValidationErrors, "image name must have at least one component")
		return parsed, &NormalizationError{
			ImageName:        imageName,
			Code:             "INVALID_FORMAT",
			Message:          "image name must have at least one component",
			ValidationErrors: parsed.ValidationErrors,
		}
	}

	// First part is distribution
	parsed.Distribution = strings.ToLower(strings.TrimSpace(parts[0]))

	// Validate distribution
	if parsed.Distribution == "" {
		parsed.ValidationErrors = append(parsed.ValidationErrors, "distribution name cannot be empty")
	} else {
		if !n.rules.DistributionNamePattern.MatchString(parsed.Distribution) {
			parsed.ValidationErrors = append(parsed.ValidationErrors, fmt.Sprintf("invalid distribution name format: %s", parsed.Distribution))
		}

		if !n.isDistributionSupported(parsed.Distribution) {
			parsed.ValidationErrors = append(parsed.ValidationErrors, fmt.Sprintf("unsupported distribution: %s", parsed.Distribution))
		}
	}

	// Remaining parts are packages
	if len(parts) > 1 {
		parsed.Packages = parts[1:]
	} else {
		parsed.Packages = make([]string, 0)
	}

	// Validate packages
	if len(parsed.Packages) > n.rules.MaxPackages {
		parsed.ValidationErrors = append(parsed.ValidationErrors, fmt.Sprintf("too many packages: %d (max: %d)", len(parsed.Packages), n.rules.MaxPackages))
	}

	for i, pkg := range parsed.Packages {
		pkg = strings.ToLower(strings.TrimSpace(pkg))
		parsed.Packages[i] = pkg

		if pkg == "" {
			parsed.ValidationErrors = append(parsed.ValidationErrors, "package name cannot be empty")
			continue
		}

		if !n.rules.PackageNamePattern.MatchString(pkg) {
			parsed.ValidationErrors = append(parsed.ValidationErrors, fmt.Sprintf("invalid package name format: %s", pkg))
		}

		if n.isPackageProhibited(pkg) {
			parsed.ValidationErrors = append(parsed.ValidationErrors, fmt.Sprintf("prohibited package name: %s", pkg))
		}
	}

	// Return error if validation failed
	if len(parsed.ValidationErrors) > 0 {
		return parsed, &NormalizationError{
			ImageName:        imageName,
			Code:             "VALIDATION_ERROR",
			Message:          "image name validation failed",
			ValidationErrors: parsed.ValidationErrors,
		}
	}

	return parsed, nil
}

// GetNormalizationRules returns the current normalization rules
func (n *DefaultImageNormalizer) GetNormalizationRules() *NormalizationRules {
	return n.rules
}

// applyDistributionAliases applies distribution aliases
func (n *DefaultImageNormalizer) applyDistributionAliases(normalized *NormalizedImage) {
	if n.rules.DistributionAliases == nil {
		return
	}

	if alias, exists := n.rules.DistributionAliases[normalized.Distribution]; exists {
		normalized.Distribution = alias
		normalized.NormalizationSteps = append(normalized.NormalizationSteps, fmt.Sprintf("applied distribution alias: %s", alias))
	}
}

// applyPackageAliases applies package aliases
func (n *DefaultImageNormalizer) applyPackageAliases(normalized *NormalizedImage) {
	if n.rules.PackageAliases == nil {
		return
	}

	for i, pkg := range normalized.Packages {
		if alias, exists := n.rules.PackageAliases[pkg]; exists {
			normalized.Packages[i] = alias
			normalized.NormalizationSteps = append(normalized.NormalizationSteps, fmt.Sprintf("applied package alias: %s -> %s", pkg, alias))
		}
	}
}

// applyLowercase converts all components to lowercase
func (n *DefaultImageNormalizer) applyLowercase(normalized *NormalizedImage) {
	if !n.rules.ForceLowercase {
		return
	}

	originalDist := normalized.Distribution
	normalized.Distribution = strings.ToLower(normalized.Distribution)
	if originalDist != normalized.Distribution {
		normalized.NormalizationSteps = append(normalized.NormalizationSteps, "converted distribution to lowercase")
	}

	for i, pkg := range normalized.Packages {
		original := pkg
		normalized.Packages[i] = strings.ToLower(pkg)
		if original != normalized.Packages[i] {
			normalized.NormalizationSteps = append(normalized.NormalizationSteps, fmt.Sprintf("converted package '%s' to lowercase", original))
		}
	}
}

// deduplicatePackages removes duplicate packages
func (n *DefaultImageNormalizer) deduplicatePackages(normalized *NormalizedImage) {
	if !n.rules.DeduplicatePackages {
		return
	}

	seen := make(map[string]bool)
	deduped := make([]string, 0, len(normalized.Packages))
	duplicatesFound := false

	for _, pkg := range normalized.Packages {
		if !seen[pkg] {
			seen[pkg] = true
			deduped = append(deduped, pkg)
		} else {
			duplicatesFound = true
		}
	}

	if duplicatesFound {
		normalized.Packages = deduped
		normalized.NormalizationSteps = append(normalized.NormalizationSteps, "removed duplicate packages")
	}
}

// sortPackages sorts packages alphabetically
func (n *DefaultImageNormalizer) sortPackages(normalized *NormalizedImage) {
	if !n.rules.SortPackages || len(normalized.Packages) <= 1 {
		return
	}

	// Check if already sorted
	sorted := make([]string, len(normalized.Packages))
	copy(sorted, normalized.Packages)
	sort.Strings(sorted)

	// Compare with original order
	needsSorting := false
	for i, pkg := range normalized.Packages {
		if pkg != sorted[i] {
			needsSorting = true
			break
		}
	}

	if needsSorting {
		normalized.Packages = sorted
		normalized.NormalizationSteps = append(normalized.NormalizationSteps, "sorted packages alphabetically")
	}
}

// isDistributionSupported checks if a distribution is supported
func (n *DefaultImageNormalizer) isDistributionSupported(distribution string) bool {
	// Apply alias first
	if n.rules.DistributionAliases != nil {
		if alias, exists := n.rules.DistributionAliases[distribution]; exists {
			distribution = alias
		}
	}

	for _, supported := range n.rules.SupportedDistributions {
		if distribution == supported {
			return true
		}
	}
	return false
}

// isPackageProhibited checks if a package is prohibited
func (n *DefaultImageNormalizer) isPackageProhibited(pkg string) bool {
	for _, prohibited := range n.rules.ProhibitedPackages {
		if pkg == prohibited {
			return true
		}
	}
	return false
}

// String returns a string representation of the normalized image
func (n *NormalizedImage) String() string {
	if n.WasNormalized {
		return fmt.Sprintf("%s (normalized from %s)", n.NormalizedName, n.OriginalName)
	}
	return n.NormalizedName
}

// GetPackageCount returns the number of packages
func (n *NormalizedImage) GetPackageCount() int {
	return len(n.Packages)
}

// HasPackage returns true if the specified package is included
func (n *NormalizedImage) HasPackage(pkg string) bool {
	for _, p := range n.Packages {
		if p == pkg {
			return true
		}
	}
	return false
}

// GetNormalizationSummary returns a summary of normalization steps
func (n *NormalizedImage) GetNormalizationSummary() string {
	if !n.WasNormalized {
		return "No normalization applied"
	}
	return strings.Join(n.NormalizationSteps, "; ")
}