package services

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/opencontainers/go-digest"
)

// DockerBuildService implements BuildService interface using Docker to build images
type DockerBuildService struct {
	mu           sync.RWMutex
	builds       map[string]*BuildStatus
	dockerClient *client.Client
	buildTimeout time.Duration
	maxRetries   int
}

// DockerBuildResult represents the result of a successful Docker image build
type DockerBuildResult struct {
	BuildID     string         `json:"buildId"`
	ImageName   string         `json:"imageName"`
	Tag         string         `json:"tag"`
	Digest      string         `json:"digest"`
	Manifest    *ImageManifest `json:"manifest"`
	BuildTime   time.Duration  `json:"buildTime"`
	ImageSize   int64          `json:"imageSize"`
}

// NewDockerBuildService creates a new Docker build service
func NewDockerBuildService() (*DockerBuildService, error) {
	dockerClient, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}

	return &DockerBuildService{
		builds:       make(map[string]*BuildStatus),
		dockerClient: dockerClient,
		buildTimeout: 10 * time.Minute,
		maxRetries:   3,
	}, nil
}

// BuildImage creates a new container image with specified packages using Docker
func (dbs *DockerBuildService) BuildImage(ctx context.Context, request *BuildRequest) (*BuildResult, error) {
	if err := dbs.validateBuildRequest(request); err != nil {
		return nil, fmt.Errorf("invalid build request: %w", err)
	}

	buildID := fmt.Sprintf("docker-build-%s-%d", request.ImageName, time.Now().UnixNano())

	buildStatus := &BuildStatus{
		BuildID:   buildID,
		Status:    "pending",
		StartTime: time.Now(),
		Progress:  0.0,
		Message:   "Build queued",
	}

	dbs.mu.Lock()
	dbs.builds[buildID] = buildStatus
	dbs.mu.Unlock()

	// Start build asynchronously
	go dbs.performBuild(ctx, buildID, request)

	// Wait for build to start and get initial status
	time.Sleep(500 * time.Millisecond)

	finalStatus, err := dbs.waitForCompletion(ctx, buildID)
	if err != nil {
		return nil, err
	}

	if finalStatus.Status == "failed" {
		return nil, fmt.Errorf("build failed: %s", finalStatus.ErrorReason)
	}

	// Get image details after successful build
	imageTag := fmt.Sprintf("%s:%s", request.ImageName, request.Tag)
	imageInspect, _, err := dbs.dockerClient.ImageInspectWithRaw(ctx, imageTag)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect built image: %w", err)
	}

	// Create manifest from Docker image
	manifest, err := dbs.createManifestFromImage(ctx, imageInspect)
	if err != nil {
		return nil, fmt.Errorf("failed to create manifest: %w", err)
	}

	result := &BuildResult{
		BuildID:   buildID,
		ImageName: request.ImageName,
		Tag:       request.Tag,
		Digest:    imageInspect.ID,
		Manifest:  manifest,
		BuildTime: time.Since(finalStatus.StartTime),
		ImageSize: imageInspect.Size,
	}

	return result, nil
}

// GetBuildStatus checks the status of an ongoing build
func (dbs *DockerBuildService) GetBuildStatus(ctx context.Context, buildID string) (*BuildStatus, error) {
	dbs.mu.RLock()
	defer dbs.mu.RUnlock()

	status, exists := dbs.builds[buildID]
	if !exists {
		return nil, fmt.Errorf("build not found: %s", buildID)
	}

	statusCopy := *status
	return &statusCopy, nil
}

// CancelBuild cancels an in-progress build
func (dbs *DockerBuildService) CancelBuild(ctx context.Context, buildID string) error {
	dbs.mu.Lock()
	defer dbs.mu.Unlock()

	status, exists := dbs.builds[buildID]
	if !exists {
		return fmt.Errorf("build not found: %s", buildID)
	}

	if status.Status == "completed" || status.Status == "failed" {
		return fmt.Errorf("cannot cancel build in status: %s", status.Status)
	}

	now := time.Now()
	status.Status = "failed"
	status.EndTime = &now
	status.Progress = 0.0
	status.ErrorReason = "Build cancelled by user"
	status.Message = "Build cancelled"

	return nil
}

// performBuild executes the actual Docker build
func (dbs *DockerBuildService) performBuild(ctx context.Context, buildID string, request *BuildRequest) {
	dbs.updateBuildStatus(buildID, "running", 0.1, "Starting Docker build", "")

	// Create build context with timeout
	buildCtx, cancel := context.WithTimeout(ctx, dbs.buildTimeout)
	defer cancel()

	// Generate Dockerfile
	dockerfile, err := dbs.generateDockerfile(request)
	if err != nil {
		dbs.failBuild(buildID, fmt.Sprintf("Failed to generate Dockerfile: %v", err))
		return
	}

	dbs.updateBuildStatus(buildID, "running", 0.2, "Generated Dockerfile", "")

	// Create build context tar
	buildContext, err := dbs.createBuildContext(dockerfile)
	if err != nil {
		dbs.failBuild(buildID, fmt.Sprintf("Failed to create build context: %v", err))
		return
	}

	dbs.updateBuildStatus(buildID, "running", 0.3, "Created build context", "")

	// Build image
	imageTag := fmt.Sprintf("%s:%s", request.ImageName, request.Tag)
	buildOptions := types.ImageBuildOptions{
		Tags:        []string{imageTag},
		Dockerfile:  "Dockerfile",
		Remove:      true,
		ForceRemove: true,
		PullParent:  true,
		Labels:      dbs.createBuildLabels(request),
	}

	response, err := dbs.dockerClient.ImageBuild(buildCtx, buildContext, buildOptions)
	if err != nil {
		dbs.failBuild(buildID, fmt.Sprintf("Failed to start Docker build: %v", err))
		return
	}
	defer response.Body.Close()

	dbs.updateBuildStatus(buildID, "running", 0.4, "Docker build started", "")

	// Process build output and update progress
	if err := dbs.processBuildOutput(buildID, response.Body); err != nil {
		dbs.failBuild(buildID, fmt.Sprintf("Build failed: %v", err))
		return
	}

	dbs.updateBuildStatus(buildID, "running", 1.0, "Build completed successfully", "")

	// Mark build as completed
	dbs.completeBuild(buildID)
}

// generateDockerfile creates a Dockerfile based on the build request
func (dbs *DockerBuildService) generateDockerfile(request *BuildRequest) (string, error) {
	var dockerfile strings.Builder

	// Choose base image based on distribution
	baseImage := dbs.getBaseImage(request.Distribution)
	dockerfile.WriteString(fmt.Sprintf("FROM %s\n\n", baseImage))

	// Add labels
	dockerfile.WriteString("LABEL builder=\"on-demand-container-registry\"\n")
	dockerfile.WriteString(fmt.Sprintf("LABEL distribution=\"%s\"\n", request.Distribution))
	dockerfile.WriteString(fmt.Sprintf("LABEL packages=\"%s\"\n", strings.Join(request.Packages, ",")))
	dockerfile.WriteString(fmt.Sprintf("LABEL build_time=\"%s\"\n", time.Now().Format(time.RFC3339)))

	// Add custom annotations as labels
	for key, value := range request.Annotations {
		dockerfile.WriteString(fmt.Sprintf("LABEL %s=\"%s\"\n", key, value))
	}

	dockerfile.WriteString("\n")

	// Update package manager and install packages
	installCmd := dbs.getInstallCommand(request.Distribution, request.Packages)
	dockerfile.WriteString(fmt.Sprintf("RUN %s\n\n", installCmd))

	// Clean up package cache
	cleanupCmd := dbs.getCleanupCommand(request.Distribution)
	if cleanupCmd != "" {
		dockerfile.WriteString(fmt.Sprintf("RUN %s\n\n", cleanupCmd))
	}

	// Set working directory
	dockerfile.WriteString("WORKDIR /\n")

	// Set default command
	dockerfile.WriteString("CMD [\"/bin/sh\"]\n")

	return dockerfile.String(), nil
}

// getBaseImage returns the appropriate base image for the distribution
func (dbs *DockerBuildService) getBaseImage(distribution string) string {
	switch strings.ToLower(distribution) {
	case "alpine":
		return "alpine:latest"
	case "ubuntu":
		return "ubuntu:latest"
	case "debian":
		return "debian:latest"
	case "centos":
		return "centos:latest"
	case "fedora":
		return "fedora:latest"
	case "amazonlinux":
		return "amazonlinux:latest"
	default:
		return "alpine:latest" // Default to Alpine for unknown distributions
	}
}

// getInstallCommand returns the package installation command for the distribution
func (dbs *DockerBuildService) getInstallCommand(distribution string, packages []string) string {
	packageList := strings.Join(packages, " ")

	switch strings.ToLower(distribution) {
	case "alpine":
		return fmt.Sprintf("apk update && apk add --no-cache %s", packageList)
	case "ubuntu", "debian":
		return fmt.Sprintf("apt-get update && apt-get install -y %s && rm -rf /var/lib/apt/lists/*", packageList)
	case "centos", "fedora":
		return fmt.Sprintf("yum update -y && yum install -y %s && yum clean all", packageList)
	case "amazonlinux":
		return fmt.Sprintf("yum update -y && yum install -y %s && yum clean all", packageList)
	default:
		return fmt.Sprintf("apk update && apk add --no-cache %s", packageList)
	}
}

// getCleanupCommand returns the cleanup command for the distribution
func (dbs *DockerBuildService) getCleanupCommand(distribution string) string {
	switch strings.ToLower(distribution) {
	case "alpine":
		return "rm -rf /var/cache/apk/*"
	case "ubuntu", "debian":
		return "" // Already cleaned in install command
	case "centos", "fedora", "amazonlinux":
		return "" // Already cleaned in install command
	default:
		return "rm -rf /var/cache/apk/*"
	}
}

// createBuildContext creates a tar archive with the Dockerfile
func (dbs *DockerBuildService) createBuildContext(dockerfile string) (io.Reader, error) {
	var buf bytes.Buffer
	tarWriter := tar.NewWriter(&buf)

	// Add Dockerfile to tar
	dockerfileBytes := []byte(dockerfile)
	header := &tar.Header{
		Name: "Dockerfile",
		Size: int64(len(dockerfileBytes)),
		Mode: 0644,
	}

	if err := tarWriter.WriteHeader(header); err != nil {
		return nil, fmt.Errorf("failed to write tar header: %w", err)
	}

	if _, err := tarWriter.Write(dockerfileBytes); err != nil {
		return nil, fmt.Errorf("failed to write Dockerfile to tar: %w", err)
	}

	if err := tarWriter.Close(); err != nil {
		return nil, fmt.Errorf("failed to close tar writer: %w", err)
	}

	return &buf, nil
}

// processBuildOutput processes Docker build output and updates progress
func (dbs *DockerBuildService) processBuildOutput(buildID string, output io.Reader) error {
	decoder := json.NewDecoder(output)
	progress := 0.4

	for decoder.More() {
		var message struct {
			Stream string `json:"stream"`
			Error  string `json:"error"`
		}

		if err := decoder.Decode(&message); err != nil {
			return fmt.Errorf("failed to decode build output: %w", err)
		}

		if message.Error != "" {
			return fmt.Errorf("docker build error: %s", message.Error)
		}

		if message.Stream != "" {
			// Update progress based on build steps
			if strings.Contains(message.Stream, "Step") {
				progress += 0.1
				if progress > 0.9 {
					progress = 0.9
				}
			}

			dbs.updateBuildStatus(buildID, "running", progress, strings.TrimSpace(message.Stream), "")
		}
	}

	return nil
}

// createManifestFromImage creates an OCI manifest from Docker image inspect data
func (dbs *DockerBuildService) createManifestFromImage(ctx context.Context, imageInspect types.ImageInspect) (*ImageManifest, error) {
	// Create a basic manifest structure
	manifest := &ImageManifest{
		SchemaVersion: 2,
		MediaType:     "application/vnd.oci.image.manifest.v1+json",
		Config: &ContentDescriptor{
			MediaType: "application/vnd.oci.image.config.v1+json",
			Size:      int64(len(imageInspect.Config.Cmd)), // Simplified size calculation
			Digest:    digest.NewDigestFromHex("sha256", imageInspect.ID[7:]).String(), // Remove "sha256:" prefix
		},
		Annotations: map[string]string{
			"org.opencontainers.image.created": imageInspect.Created,
		},
	}

	// Add layer information from RootFS
	for _, layer := range imageInspect.RootFS.Layers {
		manifest.Layers = append(manifest.Layers, &ContentDescriptor{
			MediaType: "application/vnd.oci.image.layer.v1.tar+gzip",
			Size:      imageInspect.Size / int64(len(imageInspect.RootFS.Layers)), // Rough estimate
			Digest:    layer,
		})
	}

	return manifest, nil
}

// createBuildLabels creates labels for the Docker image
func (dbs *DockerBuildService) createBuildLabels(request *BuildRequest) map[string]string {
	labels := map[string]string{
		"builder":      "on-demand-container-registry",
		"distribution": request.Distribution,
		"packages":     strings.Join(request.Packages, ","),
		"build_time":   time.Now().Format(time.RFC3339),
	}

	// Add custom annotations
	for key, value := range request.Annotations {
		labels[key] = value
	}

	return labels
}

// waitForCompletion waits for a build to complete
func (dbs *DockerBuildService) waitForCompletion(ctx context.Context, buildID string) (*BuildStatus, error) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	timeout := time.NewTimer(dbs.buildTimeout)
	defer timeout.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("context cancelled while waiting for build completion")
		case <-timeout.C:
			dbs.failBuild(buildID, "Build timeout exceeded")
			return nil, fmt.Errorf("build timeout exceeded")
		case <-ticker.C:
			status, err := dbs.GetBuildStatus(ctx, buildID)
			if err != nil {
				return nil, err
			}

			if status.Status == "completed" || status.Status == "failed" {
				return status, nil
			}
		}
	}
}

// updateBuildStatus updates the status of a build
func (dbs *DockerBuildService) updateBuildStatus(buildID, status string, progress float64, message, errorReason string) {
	dbs.mu.Lock()
	defer dbs.mu.Unlock()

	if build, exists := dbs.builds[buildID]; exists {
		build.Status = status
		build.Progress = progress
		build.Message = message
		if errorReason != "" {
			build.ErrorReason = errorReason
		}
	}
}

// failBuild marks a build as failed
func (dbs *DockerBuildService) failBuild(buildID, errorReason string) {
	dbs.mu.Lock()
	defer dbs.mu.Unlock()

	if build, exists := dbs.builds[buildID]; exists {
		now := time.Now()
		build.Status = "failed"
		build.EndTime = &now
		build.ErrorReason = errorReason
		build.Message = "Build failed"
	}
}

// completeBuild marks a build as completed
func (dbs *DockerBuildService) completeBuild(buildID string) {
	dbs.mu.Lock()
	defer dbs.mu.Unlock()

	if build, exists := dbs.builds[buildID]; exists {
		now := time.Now()
		build.Status = "completed"
		build.EndTime = &now
		build.Message = "Build completed successfully"
	}
}

// validateBuildRequest validates the build request
func (dbs *DockerBuildService) validateBuildRequest(request *BuildRequest) error {
	if request.ImageName == "" {
		return fmt.Errorf("image name is required")
	}

	if request.Distribution == "" {
		return fmt.Errorf("distribution is required")
	}

	if len(request.Packages) == 0 {
		return fmt.Errorf("at least one package is required")
	}

	if request.Tag == "" {
		request.Tag = "latest"
	}

	// Validate distribution
	validDistributions := map[string]bool{
		"alpine":      true,
		"ubuntu":      true,
		"debian":      true,
		"centos":      true,
		"fedora":      true,
		"amazonlinux": true,
	}

	if !validDistributions[strings.ToLower(request.Distribution)] {
		return fmt.Errorf("unsupported distribution: %s", request.Distribution)
	}

	return nil
}

// Close closes the Docker client connection
func (dbs *DockerBuildService) Close() error {
	if dbs.dockerClient != nil {
		return dbs.dockerClient.Close()
	}
	return nil
}

// GetActiveBuilds returns a list of active build IDs
func (dbs *DockerBuildService) GetActiveBuilds() []string {
	dbs.mu.RLock()
	defer dbs.mu.RUnlock()

	var activeBuilds []string
	for buildID, status := range dbs.builds {
		if status.Status == "pending" || status.Status == "running" {
			activeBuilds = append(activeBuilds, buildID)
		}
	}
	return activeBuilds
}

// ClearCompletedBuilds removes completed and failed builds from memory
func (dbs *DockerBuildService) ClearCompletedBuilds() {
	dbs.mu.Lock()
	defer dbs.mu.Unlock()

	for buildID, status := range dbs.builds {
		if status.Status == "completed" || status.Status == "failed" {
			delete(dbs.builds, buildID)
		}
	}
}