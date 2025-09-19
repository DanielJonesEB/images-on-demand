package services

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"

	"on-demand-container-registry/src/models"
)

type ImageManifest struct {
	SchemaVersion int                 `json:"schemaVersion"`
	MediaType     string              `json:"mediaType"`
	Config        *ContentDescriptor  `json:"config"`
	Layers        []*ContentDescriptor `json:"layers"`
	Annotations   map[string]string   `json:"annotations,omitempty"`
}

type ContentDescriptor struct {
	MediaType string `json:"mediaType"`
	Size      int64  `json:"size"`
	Digest    string `json:"digest"`
}

type RegistryInfo struct {
	Type        string            `json:"type"`
	URL         string            `json:"url"`
	Namespace   string            `json:"namespace"`
	Connected   bool              `json:"connected"`
	Version     string            `json:"version,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type MockBackingRegistry struct {
	mu          sync.RWMutex
	images      map[string]*models.ContainerImage
	blobs       map[string][]byte
	registryInfo *RegistryInfo
}

func NewMockBackingRegistry() *MockBackingRegistry {
	mbr := &MockBackingRegistry{
		images: make(map[string]*models.ContainerImage),
		blobs:  make(map[string][]byte),
		registryInfo: &RegistryInfo{
			Type:      "mock",
			URL:       "mock://registry",
			Namespace: "test",
			Connected: true,
			Version:   "1.0.0",
			Metadata: map[string]string{
				"created": "for-testing",
			},
		},
	}

	// Pre-populate with test images for integration tests
	mbr.AddMockImage("alpine-curl", "latest", "sha256:test-alpine-curl", []byte(`{"test": "alpine-curl"}`), 1024)

	// Add images for name normalization tests
	mbr.AddMockImage("alpine-curl-git", "latest", "sha256:test-alpine-curl-git", []byte(`{"test": "alpine-curl-git"}`), 1024)
	mbr.AddMockImage("ubuntu-git-python", "latest", "sha256:test-ubuntu-git-python", []byte(`{"test": "ubuntu-git-python"}`), 1024)

	return mbr
}

func (mbr *MockBackingRegistry) CheckImageExists(ctx context.Context, imageName, tag string) (bool, error) {
	mbr.mu.RLock()
	defer mbr.mu.RUnlock()

	key := mbr.makeImageKey(imageName, tag)
	_, exists := mbr.images[key]
	return exists, nil
}

func (mbr *MockBackingRegistry) GetManifest(ctx context.Context, imageName, tag string) (*ImageManifest, error) {
	mbr.mu.RLock()
	defer mbr.mu.RUnlock()

	key := mbr.makeImageKey(imageName, tag)
	image, exists := mbr.images[key]
	if !exists {
		return nil, fmt.Errorf("image not found: %s:%s", imageName, tag)
	}

	image.UpdateLastAccessed()

	manifest := &ImageManifest{
		SchemaVersion: 2,
		MediaType:     "application/vnd.oci.image.manifest.v1+json",
		Config: &ContentDescriptor{
			MediaType: "application/vnd.docker.container.image.v1+json",
			Size:      1024,
			Digest:    "sha256:config123",
		},
		Layers: []*ContentDescriptor{
			{
				MediaType: "application/vnd.docker.image.rootfs.diff.tar.gzip",
				Size:      image.Size,
				Digest:    image.Digest,
			},
		},
		Annotations: map[string]string{
			"org.opencontainers.image.created": image.CreatedAt.Format("2006-01-02T15:04:05Z"),
		},
	}

	return manifest, nil
}

func (mbr *MockBackingRegistry) GetBlob(ctx context.Context, imageName, digest string) (io.ReadCloser, error) {
	mbr.mu.RLock()
	defer mbr.mu.RUnlock()

	blob, exists := mbr.blobs[digest]
	if !exists {
		return nil, fmt.Errorf("blob not found: %s", digest)
	}

	return io.NopCloser(strings.NewReader(string(blob))), nil
}

func (mbr *MockBackingRegistry) ListTags(ctx context.Context, imageName string) ([]string, error) {
	mbr.mu.RLock()
	defer mbr.mu.RUnlock()

	var tags []string
	for key := range mbr.images {
		if strings.HasPrefix(key, imageName+":") {
			tag := strings.TrimPrefix(key, imageName+":")
			tags = append(tags, tag)
		}
	}

	if len(tags) == 0 {
		return nil, fmt.Errorf("no tags found for image: %s", imageName)
	}

	return tags, nil
}

func (mbr *MockBackingRegistry) PushImage(ctx context.Context, imageName, tag string, manifest *ImageManifest) error {
	mbr.mu.Lock()
	defer mbr.mu.Unlock()

	key := mbr.makeImageKey(imageName, tag)

	manifestBytes := []byte(fmt.Sprintf(`{"schemaVersion": %d, "mediaType": "%s"}`, manifest.SchemaVersion, manifest.MediaType))

	image := models.NewContainerImage(
		imageName,
		mbr.registryInfo.URL,
		"sha256:abc123",
		manifestBytes,
		1024,
	)

	mbr.images[key] = image

	for _, layer := range manifest.Layers {
		mbr.blobs[layer.Digest] = []byte("mock-layer-content")
	}

	if manifest.Config != nil {
		mbr.blobs[manifest.Config.Digest] = []byte("mock-config-content")
	}

	return nil
}

func (mbr *MockBackingRegistry) GetRegistryInfo(ctx context.Context) (*RegistryInfo, error) {
	return mbr.registryInfo, nil
}

func (mbr *MockBackingRegistry) makeImageKey(imageName, tag string) string {
	if tag == "" {
		tag = "latest"
	}
	return fmt.Sprintf("%s:%s", imageName, tag)
}

func (mbr *MockBackingRegistry) AddMockImage(imageName, tag, digest string, manifest []byte, size int64) {
	mbr.mu.Lock()
	defer mbr.mu.Unlock()

	key := mbr.makeImageKey(imageName, tag)
	image := models.NewContainerImage(imageName, mbr.registryInfo.URL, digest, manifest, size)
	mbr.images[key] = image

	mbr.blobs[digest] = []byte("mock-blob-content")
}

func (mbr *MockBackingRegistry) AddMockBlob(digest string, content []byte) {
	mbr.mu.Lock()
	defer mbr.mu.Unlock()

	mbr.blobs[digest] = content
}

func (mbr *MockBackingRegistry) RemoveMockImage(imageName, tag string) {
	mbr.mu.Lock()
	defer mbr.mu.Unlock()

	key := mbr.makeImageKey(imageName, tag)
	delete(mbr.images, key)
}

func (mbr *MockBackingRegistry) ClearAll() {
	mbr.mu.Lock()
	defer mbr.mu.Unlock()

	mbr.images = make(map[string]*models.ContainerImage)
	mbr.blobs = make(map[string][]byte)
}

func (mbr *MockBackingRegistry) GetImageCount() int {
	mbr.mu.RLock()
	defer mbr.mu.RUnlock()

	return len(mbr.images)
}