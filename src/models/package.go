package models

import (
	"fmt"
	"regexp"
)

type PackageManager string

const (
	PackageManagerAPK PackageManager = "apk"
	PackageManagerAPT PackageManager = "apt"
	PackageManagerYUM PackageManager = "yum"
	PackageManagerDNF PackageManager = "dnf"
)

var validPackageManagers = map[PackageManager]bool{
	PackageManagerAPK: true,
	PackageManagerAPT: true,
	PackageManagerYUM: true,
	PackageManagerDNF: true,
}

func (pm PackageManager) IsValid() bool {
	return validPackageManagers[pm]
}

func (pm PackageManager) String() string {
	return string(pm)
}

func ParsePackageManager(s string) (PackageManager, error) {
	pm := PackageManager(s)
	if !pm.IsValid() {
		return "", fmt.Errorf("invalid package manager: %s", s)
	}
	return pm, nil
}

type Package struct {
	Name        string         `json:"name"`
	Manager     PackageManager `json:"manager"`
	Version     string         `json:"version,omitempty"`
	Description string         `json:"description"`
}

func NewPackage(name string, manager PackageManager) *Package {
	return &Package{
		Name:        name,
		Manager:     manager,
		Version:     "",
		Description: "",
	}
}

func (p *Package) Validate() error {
	if p.Name == "" {
		return fmt.Errorf("package name is required")
	}

	if !p.Manager.IsValid() {
		return fmt.Errorf("package manager must be supported")
	}

	if err := p.validateNameForManager(); err != nil {
		return fmt.Errorf("invalid package name for manager %s: %w", p.Manager, err)
	}

	return nil
}

func (p *Package) validateNameForManager() error {
	switch p.Manager {
	case PackageManagerAPK:
		return p.validateAPKName()
	case PackageManagerAPT:
		return p.validateAPTName()
	case PackageManagerYUM, PackageManagerDNF:
		return p.validateRPMName()
	default:
		return fmt.Errorf("unsupported package manager: %s", p.Manager)
	}
}

var (
	apkNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-_.+]*$`)
	aptNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-.+]*$`)
	rpmNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-_.+]*$`)
)

func (p *Package) validateAPKName() error {
	if !apkNamePattern.MatchString(p.Name) {
		return fmt.Errorf("APK package name must match pattern: ^[a-z0-9][a-z0-9-_.+]*$")
	}
	return nil
}

func (p *Package) validateAPTName() error {
	if !aptNamePattern.MatchString(p.Name) {
		return fmt.Errorf("APT package name must match pattern: ^[a-z0-9][a-z0-9-.+]*$")
	}
	return nil
}

func (p *Package) validateRPMName() error {
	if !rpmNamePattern.MatchString(p.Name) {
		return fmt.Errorf("RPM package name must match pattern: ^[a-zA-Z0-9][a-zA-Z0-9-_.+]*$")
	}
	return nil
}

type Distribution struct {
	Name           string         `json:"name"`
	PackageManager PackageManager `json:"packageManager"`
	BaseImage      string         `json:"baseImage"`
	Supported      bool           `json:"supported"`
}

var validDistributionNamePattern = regexp.MustCompile(`^[a-z0-9]+$`)

func NewDistribution(name string, packageManager PackageManager, baseImage string) *Distribution {
	return &Distribution{
		Name:           name,
		PackageManager: packageManager,
		BaseImage:      baseImage,
		Supported:      true,
	}
}

func (d *Distribution) Validate() error {
	if d.Name == "" {
		return fmt.Errorf("distribution name is required")
	}

	if !validDistributionNamePattern.MatchString(d.Name) {
		return fmt.Errorf("distribution name must be lowercase alphanumeric")
	}

	if !d.PackageManager.IsValid() {
		return fmt.Errorf("package manager must be supported")
	}

	if d.BaseImage == "" {
		return fmt.Errorf("base image is required")
	}

	if err := d.validatePackageManagerCompatibility(); err != nil {
		return err
	}

	return nil
}

func (d *Distribution) validatePackageManagerCompatibility() error {
	compatibleManagers := map[string][]PackageManager{
		"alpine": {PackageManagerAPK},
		"ubuntu": {PackageManagerAPT},
		"debian": {PackageManagerAPT},
		"fedora": {PackageManagerDNF},
		"centos": {PackageManagerYUM},
		"rhel":   {PackageManagerYUM},
	}

	if compatible, exists := compatibleManagers[d.Name]; exists {
		for _, pm := range compatible {
			if pm == d.PackageManager {
				return nil
			}
		}
		return fmt.Errorf("package manager %s is not compatible with distribution %s", d.PackageManager, d.Name)
	}

	return nil
}