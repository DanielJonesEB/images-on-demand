package models

import (
	"fmt"
	"regexp"
	"strings"
)

// Package represents a software package that can be installed in a container
type Package struct {
	// Package name (e.g., "curl", "git", "python")
	Name string `json:"name"`

	// Version constraint (e.g., ">=1.0.0", "latest")
	Version string `json:"version,omitempty"`

	// Package description
	Description string `json:"description,omitempty"`

	// Package manager this package belongs to
	PackageManager string `json:"package_manager"`

	// Distribution this package is available for
	Distribution string `json:"distribution"`

	// Package category/group
	Category string `json:"category,omitempty"`

	// Whether this package is essential/required
	Essential bool `json:"essential"`

	// Installation size in bytes
	InstallSize int64 `json:"install_size,omitempty"`

	// Dependencies (other package names)
	Dependencies []string `json:"dependencies,omitempty"`

	// Conflicts with these packages
	Conflicts []string `json:"conflicts,omitempty"`

	// Suggests these packages
	Suggests []string `json:"suggests,omitempty"`

	// Installation command template
	InstallCommand string `json:"install_command,omitempty"`

	// Verification command to check if installed
	VerifyCommand string `json:"verify_command,omitempty"`

	// Package metadata
	Metadata map[string]string `json:"metadata,omitempty"`
}

// PackageManager represents a package management system
type PackageManager struct {
	// Package manager name (e.g., "apk", "apt", "yum")
	Name string `json:"name"`

	// Human-readable display name
	DisplayName string `json:"display_name"`

	// Supported distributions
	SupportedDistributions []string `json:"supported_distributions"`

	// Package installation command template
	InstallCommand string `json:"install_command"`

	// Package search command template
	SearchCommand string `json:"search_command"`

	// Package list command template
	ListCommand string `json:"list_command"`

	// Package update command template
	UpdateCommand string `json:"update_command"`

	// Package verification command template
	VerifyCommand string `json:"verify_command"`

	// Environment setup commands
	SetupCommands []string `json:"setup_commands,omitempty"`

	// Package cache directory
	CacheDirectory string `json:"cache_directory,omitempty"`

	// Package repository configuration
	Repositories []Repository `json:"repositories,omitempty"`
}

// Repository represents a package repository
type Repository struct {
	// Repository name
	Name string `json:"name"`

	// Repository URL
	URL string `json:"url"`

	// Repository distribution/suite
	Distribution string `json:"distribution"`

	// Repository components
	Components []string `json:"components,omitempty"`

	// Whether this repository is enabled
	Enabled bool `json:"enabled"`

	// Repository priority
	Priority int `json:"priority"`

	// GPG key information
	GPGKey string `json:"gpg_key,omitempty"`
}

// Distribution represents a Linux distribution
type Distribution struct {
	// Distribution name (e.g., "alpine", "ubuntu")
	Name string `json:"name"`

	// Human-readable display name
	DisplayName string `json:"display_name"`

	// Distribution version/release
	Version string `json:"version"`

	// Code name (e.g., "jammy", "focal")
	CodeName string `json:"code_name,omitempty"`

	// Base Docker image
	BaseImage string `json:"base_image"`

	// Package manager used by this distribution
	PackageManager string `json:"package_manager"`

	// Supported architectures
	SupportedArchitectures []string `json:"supported_architectures"`

	// Default packages always installed
	DefaultPackages []string `json:"default_packages,omitempty"`

	// Essential packages that cannot be removed
	EssentialPackages []string `json:"essential_packages,omitempty"`

	// Distribution-specific configuration
	Configuration map[string]string `json:"configuration,omitempty"`
}

// PackageValidationRules defines validation rules for packages
type PackageValidationRules struct {
	// Valid package name pattern
	NamePattern *regexp.Regexp

	// Maximum package name length
	MaxNameLength int

	// Valid version pattern
	VersionPattern *regexp.Regexp

	// Prohibited package names
	ProhibitedNames []string

	// Required package managers
	RequiredPackageManagers []string
}

// DefaultPackageValidationRules returns default validation rules
func DefaultPackageValidationRules() *PackageValidationRules {
	return &PackageValidationRules{
		NamePattern:    regexp.MustCompile(`^[a-z][a-z0-9\-+\.]*[a-z0-9]$|^[a-z]$`),
		MaxNameLength:  64,
		VersionPattern: regexp.MustCompile(`^[a-zA-Z0-9\-+\.~:]*$`),
		ProhibitedNames: []string{
			"", "root", "admin", "system", "kernel", "init",
		},
		RequiredPackageManagers: []string{"apk", "apt"},
	}
}

// NewPackage creates a new Package instance
func NewPackage(name, packageManager, distribution string) *Package {
	return &Package{
		Name:           strings.ToLower(strings.TrimSpace(name)),
		PackageManager: packageManager,
		Distribution:   distribution,
		Essential:      false,
		Metadata:       make(map[string]string),
		Dependencies:   make([]string, 0),
		Conflicts:      make([]string, 0),
		Suggests:       make([]string, 0),
	}
}

// Validate validates the package according to rules
func (p *Package) Validate(rules *PackageValidationRules) error {
	var errors []string

	// Validate package name
	if p.Name == "" {
		errors = append(errors, "package name cannot be empty")
	} else {
		// Check name pattern
		if !rules.NamePattern.MatchString(p.Name) {
			errors = append(errors, fmt.Sprintf("invalid package name format: %s", p.Name))
		}

		// Check name length
		if len(p.Name) > rules.MaxNameLength {
			errors = append(errors, fmt.Sprintf("package name too long: %d characters (max: %d)", len(p.Name), rules.MaxNameLength))
		}

		// Check prohibited names
		for _, prohibited := range rules.ProhibitedNames {
			if p.Name == prohibited {
				errors = append(errors, fmt.Sprintf("prohibited package name: %s", p.Name))
				break
			}
		}
	}

	// Validate version format
	if p.Version != "" && !rules.VersionPattern.MatchString(p.Version) {
		errors = append(errors, fmt.Sprintf("invalid version format: %s", p.Version))
	}

	// Validate package manager
	if p.PackageManager == "" {
		errors = append(errors, "package manager cannot be empty")
	} else {
		valid := false
		for _, required := range rules.RequiredPackageManagers {
			if p.PackageManager == required {
				valid = true
				break
			}
		}
		if !valid {
			errors = append(errors, fmt.Sprintf("unsupported package manager: %s", p.PackageManager))
		}
	}

	// Validate distribution
	if p.Distribution == "" {
		errors = append(errors, "distribution cannot be empty")
	}

	if len(errors) > 0 {
		return fmt.Errorf("package validation failed: %v", errors)
	}

	return nil
}

// GetInstallCommand returns the install command for this package
func (p *Package) GetInstallCommand() string {
	if p.InstallCommand != "" {
		return p.InstallCommand
	}

	// Generate default install command based on package manager
	switch p.PackageManager {
	case "apk":
		if p.Version != "" {
			return fmt.Sprintf("apk add %s=%s", p.Name, p.Version)
		}
		return fmt.Sprintf("apk add %s", p.Name)
	case "apt":
		if p.Version != "" {
			return fmt.Sprintf("apt-get install -y %s=%s", p.Name, p.Version)
		}
		return fmt.Sprintf("apt-get install -y %s", p.Name)
	case "yum":
		if p.Version != "" {
			return fmt.Sprintf("yum install -y %s-%s", p.Name, p.Version)
		}
		return fmt.Sprintf("yum install -y %s", p.Name)
	default:
		return fmt.Sprintf("install %s", p.Name)
	}
}

// GetVerifyCommand returns the verification command for this package
func (p *Package) GetVerifyCommand() string {
	if p.VerifyCommand != "" {
		return p.VerifyCommand
	}

	// Generate default verify command based on package manager
	switch p.PackageManager {
	case "apk":
		return fmt.Sprintf("apk info %s", p.Name)
	case "apt":
		return fmt.Sprintf("dpkg -s %s", p.Name)
	case "yum":
		return fmt.Sprintf("rpm -q %s", p.Name)
	default:
		return fmt.Sprintf("which %s", p.Name)
	}
}

// SetMetadata sets a metadata key-value pair
func (p *Package) SetMetadata(key, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}
	p.Metadata[key] = value
}

// GetMetadata gets a metadata value by key
func (p *Package) GetMetadata(key string) (string, bool) {
	if p.Metadata == nil {
		return "", false
	}
	value, exists := p.Metadata[key]
	return value, exists
}

// AddDependency adds a package dependency
func (p *Package) AddDependency(dep string) {
	for _, existing := range p.Dependencies {
		if existing == dep {
			return // Already exists
		}
	}
	p.Dependencies = append(p.Dependencies, dep)
}

// AddConflict adds a package conflict
func (p *Package) AddConflict(conflict string) {
	for _, existing := range p.Conflicts {
		if existing == conflict {
			return // Already exists
		}
	}
	p.Conflicts = append(p.Conflicts, conflict)
}

// String returns a string representation of the package
func (p *Package) String() string {
	if p.Version != "" {
		return fmt.Sprintf("%s=%s", p.Name, p.Version)
	}
	return p.Name
}

// GetFullName returns the full package name including distribution and manager
func (p *Package) GetFullName() string {
	return fmt.Sprintf("%s/%s:%s", p.Distribution, p.PackageManager, p.Name)
}