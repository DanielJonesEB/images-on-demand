package services

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type ImageNormalizer struct {
	supportedDistributions map[string]bool
}

type NormalizedImage struct {
	Original     string   `json:"original"`
	Normalized   string   `json:"normalized"`
	Distribution string   `json:"distribution"`
	Packages     []string `json:"packages"`
}

var validImageNamePattern = regexp.MustCompile(`^[a-z]+(-[a-z0-9]+)*$`)

func NewImageNormalizer() *ImageNormalizer {
	return &ImageNormalizer{
		supportedDistributions: map[string]bool{
			"alpine": true,
			"ubuntu": true,
			"debian": true,
			"fedora": true,
			"centos": true,
			"rhel":   true,
		},
	}
}

func (in *ImageNormalizer) Normalize(imageName string) (*NormalizedImage, error) {
	if err := in.Validate(imageName); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	parts := strings.Split(imageName, "-")
	if len(parts) < 2 {
		return nil, fmt.Errorf("image name must contain at least distribution and one package")
	}

	distribution := parts[0]
	if !in.supportedDistributions[distribution] {
		return nil, fmt.Errorf("unsupported distribution: %s", distribution)
	}

	packages := parts[1:]

	normalizedPackages := in.normalizePackages(packages)

	normalized := distribution + "-" + strings.Join(normalizedPackages, "-")

	return &NormalizedImage{
		Original:     imageName,
		Normalized:   normalized,
		Distribution: distribution,
		Packages:     normalizedPackages,
	}, nil
}

func (in *ImageNormalizer) Validate(imageName string) error {
	if imageName == "" {
		return fmt.Errorf("image name cannot be empty")
	}

	if !validImageNamePattern.MatchString(imageName) {
		return fmt.Errorf("image name must match pattern ^[a-z]+(-[a-z0-9]+)*$")
	}

	parts := strings.Split(imageName, "-")
	if len(parts) < 2 {
		return fmt.Errorf("image name must contain at least distribution and one package")
	}

	distribution := parts[0]
	if !in.supportedDistributions[distribution] {
		return fmt.Errorf("unsupported distribution: %s", distribution)
	}

	packages := parts[1:]
	if len(packages) == 0 {
		return fmt.Errorf("at least one package must be specified")
	}

	for _, pkg := range packages {
		if pkg == "" {
			return fmt.Errorf("package name cannot be empty")
		}
		if !regexp.MustCompile(`^[a-z0-9]+$`).MatchString(pkg) {
			return fmt.Errorf("package name %s must be lowercase alphanumeric", pkg)
		}
	}

	return nil
}

func (in *ImageNormalizer) normalizePackages(packages []string) []string {
	packageMap := make(map[string]bool)
	for _, pkg := range packages {
		if pkg != "" {
			packageMap[pkg] = true
		}
	}

	normalized := make([]string, 0, len(packageMap))
	for pkg := range packageMap {
		normalized = append(normalized, pkg)
	}

	sort.Strings(normalized)
	return normalized
}

func (in *ImageNormalizer) AddSupportedDistribution(distribution string) {
	in.supportedDistributions[distribution] = true
}

func (in *ImageNormalizer) RemoveSupportedDistribution(distribution string) {
	delete(in.supportedDistributions, distribution)
}

func (in *ImageNormalizer) IsSupportedDistribution(distribution string) bool {
	return in.supportedDistributions[distribution]
}

func (in *ImageNormalizer) GetSupportedDistributions() []string {
	distributions := make([]string, 0, len(in.supportedDistributions))
	for dist := range in.supportedDistributions {
		distributions = append(distributions, dist)
	}
	sort.Strings(distributions)
	return distributions
}