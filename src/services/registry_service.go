package services

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"
)

type BackingRegistry interface {
	CheckImageExists(ctx context.Context, imageName, tag string) (bool, error)
	GetManifest(ctx context.Context, imageName, tag string) (*ImageManifest, error)
	GetBlob(ctx context.Context, imageName, digest string) (io.ReadCloser, error)
	ListTags(ctx context.Context, imageName string) ([]string, error)
	PushImage(ctx context.Context, imageName, tag string, manifest *ImageManifest) error
	GetRegistryInfo(ctx context.Context) (*RegistryInfo, error)
}

type BuildService interface {
	BuildImage(ctx context.Context, request *BuildRequest) (*BuildResult, error)
	GetBuildStatus(ctx context.Context, buildID string) (*BuildStatus, error)
	CancelBuild(ctx context.Context, buildID string) error
}

type RegistryService struct {
	backingRegistry    BackingRegistry
	buildService       BuildService
	imageNormalizer    *ImageNormalizer
	requestCoordinator *RequestCoordinator
	logger             *slog.Logger
}

type RegistryServiceConfig struct {
	BackingRegistry    BackingRegistry
	BuildService       BuildService
	ImageNormalizer    *ImageNormalizer
	RequestCoordinator *RequestCoordinator
	Logger             *slog.Logger
}

func NewRegistryService(config *RegistryServiceConfig) *RegistryService {
	logger := config.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &RegistryService{
		backingRegistry:    config.BackingRegistry,
		buildService:       config.BuildService,
		imageNormalizer:    config.ImageNormalizer,
		requestCoordinator: config.RequestCoordinator,
		logger:             logger,
	}
}

func (rs *RegistryService) GetManifest(ctx context.Context, imageName, reference string) (*ImageManifest, error) {
	rs.logger.Info("Getting manifest", "image", imageName, "reference", reference)

	normalizedImage, err := rs.imageNormalizer.Normalize(imageName)
	if err != nil {
		return nil, fmt.Errorf("failed to normalize image name: %w", err)
	}

	exists, err := rs.backingRegistry.CheckImageExists(ctx, normalizedImage.Normalized, reference)
	if err != nil {
		return nil, fmt.Errorf("failed to check image existence: %w", err)
	}

	if exists {
		rs.logger.Info("Image exists in backing registry", "image", normalizedImage.Normalized)
		return rs.backingRegistry.GetManifest(ctx, normalizedImage.Normalized, reference)
	}

	rs.logger.Info("Image not found, triggering build", "image", normalizedImage.Normalized)
	return rs.buildAndGetManifest(ctx, normalizedImage, reference)
}

func (rs *RegistryService) buildAndGetManifest(ctx context.Context, normalizedImage *NormalizedImage, tag string) (*ImageManifest, error) {
	buildFn := func() (*BuildResult, error) {
		buildRequest := &BuildRequest{
			ImageName:    normalizedImage.Normalized,
			Distribution: normalizedImage.Distribution,
			Packages:     normalizedImage.Packages,
			Tag:          tag,
		}

		return rs.buildService.BuildImage(ctx, buildRequest)
	}

	buildResult, err := rs.requestCoordinator.GetOrCreateBuild(ctx, normalizedImage.Normalized, buildFn)
	if err != nil {
		return nil, fmt.Errorf("failed to build image: %w", err)
	}

	err = rs.backingRegistry.PushImage(ctx, normalizedImage.Normalized, tag, buildResult.Manifest)
	if err != nil {
		rs.logger.Error("Failed to push built image to backing registry", "error", err)
	}

	return buildResult.Manifest, nil
}

func (rs *RegistryService) GetBlob(ctx context.Context, imageName, digest string) (io.ReadCloser, error) {
	rs.logger.Info("Getting blob", "image", imageName, "digest", digest)

	normalizedImage, err := rs.imageNormalizer.Normalize(imageName)
	if err != nil {
		return nil, fmt.Errorf("failed to normalize image name: %w", err)
	}

	return rs.backingRegistry.GetBlob(ctx, normalizedImage.Normalized, digest)
}

func (rs *RegistryService) ListTags(ctx context.Context, imageName string) ([]string, error) {
	rs.logger.Info("Listing tags", "image", imageName)

	normalizedImage, err := rs.imageNormalizer.Normalize(imageName)
	if err != nil {
		return nil, fmt.Errorf("failed to normalize image name: %w", err)
	}

	return rs.backingRegistry.ListTags(ctx, normalizedImage.Normalized)
}

func (rs *RegistryService) CheckVersion(ctx context.Context) error {
	rs.logger.Info("Checking registry version")
	return nil
}

func (rs *RegistryService) GetHealth(ctx context.Context) (*HealthStatus, error) {
	rs.logger.Info("Checking health")

	registryInfo, err := rs.backingRegistry.GetRegistryInfo(ctx)
	if err != nil {
		return &HealthStatus{
			Status:    "unhealthy",
			Timestamp: time.Now(),
			Details: map[string]string{
				"backing_registry": "disconnected",
				"error":            err.Error(),
			},
		}, nil
	}

	pendingBuilds := 0
	for _, imageName := range []string{} {
		pendingBuilds += rs.requestCoordinator.GetPendingRequests(imageName)
	}

	return &HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now(),
		Details: map[string]string{
			"backing_registry": registryInfo.Type,
			"registry_url":     registryInfo.URL,
			"connected":        fmt.Sprintf("%t", registryInfo.Connected),
			"pending_builds":   fmt.Sprintf("%d", pendingBuilds),
		},
	}, nil
}

func (rs *RegistryService) GetRegistryInfo(ctx context.Context) (*RegistryInfo, error) {
	return rs.backingRegistry.GetRegistryInfo(ctx)
}

type HealthStatus struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Details   map[string]string `json:"details"`
}