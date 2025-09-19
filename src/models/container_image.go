package models

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"time"
)

type ContainerImage struct {
	Name         string    `json:"name"`
	Registry     string    `json:"registry"`
	Digest       string    `json:"digest"`
	Manifest     []byte    `json:"manifest"`
	Size         int64     `json:"size"`
	CreatedAt    time.Time `json:"createdAt"`
	LastAccessed time.Time `json:"lastAccessed"`
}

var validSHA256Pattern = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)

func NewContainerImage(name, registry, digest string, manifest []byte, size int64) *ContainerImage {
	now := time.Now()
	return &ContainerImage{
		Name:         name,
		Registry:     registry,
		Digest:       digest,
		Manifest:     manifest,
		Size:         size,
		CreatedAt:    now,
		LastAccessed: now,
	}
}

func (ci *ContainerImage) Validate() error {
	if ci.Name == "" {
		return fmt.Errorf("name is required")
	}

	if ci.Registry == "" {
		return fmt.Errorf("registry is required")
	}

	if ci.Digest == "" {
		return fmt.Errorf("digest is required")
	}

	if !validSHA256Pattern.MatchString(ci.Digest) {
		return fmt.Errorf("digest must be valid SHA256 format")
	}

	if len(ci.Manifest) == 0 {
		return fmt.Errorf("manifest is required")
	}

	if ci.Size <= 0 {
		return fmt.Errorf("size must be positive")
	}

	return nil
}

func (ci *ContainerImage) UpdateLastAccessed() {
	ci.LastAccessed = time.Now()
}

func (ci *ContainerImage) VerifyManifestDigest() error {
	hash := sha256.Sum256(ci.Manifest)
	expectedDigest := fmt.Sprintf("sha256:%x", hash)

	if ci.Digest != expectedDigest {
		return fmt.Errorf("manifest digest mismatch: expected %s, got %s", expectedDigest, ci.Digest)
	}

	return nil
}