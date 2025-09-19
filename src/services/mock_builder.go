package services

import (
	"context"
	"crypto/sha256"
	"fmt"
	"sync"
	"time"
)

type BuildRequest struct {
	ImageName    string            `json:"imageName"`
	Distribution string            `json:"distribution"`
	Packages     []string          `json:"packages"`
	Tag          string            `json:"tag"`
	Annotations  map[string]string `json:"annotations,omitempty"`
}

type BuildStatus struct {
	BuildID     string        `json:"buildId"`
	Status      string        `json:"status"`
	StartTime   time.Time     `json:"startTime"`
	EndTime     *time.Time    `json:"endTime,omitempty"`
	Progress    float64       `json:"progress"`
	Message     string        `json:"message,omitempty"`
	ErrorReason string        `json:"errorReason,omitempty"`
}

type MockBuildService struct {
	mu          sync.RWMutex
	builds      map[string]*BuildStatus
	buildDelay  time.Duration
	failureRate float64
}

func NewMockBuildService() *MockBuildService {
	return &MockBuildService{
		builds:      make(map[string]*BuildStatus),
		buildDelay:  2 * time.Second,
		failureRate: 0.0,
	}
}

func (mbs *MockBuildService) BuildImage(ctx context.Context, request *BuildRequest) (*BuildResult, error) {
	if err := mbs.validateBuildRequest(request); err != nil {
		return nil, fmt.Errorf("invalid build request: %w", err)
	}

	buildID := fmt.Sprintf("build-%s-%d", request.ImageName, time.Now().UnixNano())

	buildStatus := &BuildStatus{
		BuildID:   buildID,
		Status:    "pending",
		StartTime: time.Now(),
		Progress:  0.0,
		Message:   "Build queued",
	}

	mbs.mu.Lock()
	mbs.builds[buildID] = buildStatus
	mbs.mu.Unlock()

	fmt.Printf("DEBUG: Starting goroutine to simulate build %s\n", buildID)
	go mbs.simulateBuild(ctx, buildID, request)

	// Wait for build to complete by polling status
	fmt.Printf("DEBUG: Starting polling loop for build %s\n", buildID)
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("DEBUG: Context cancelled for build %s\n", buildID)
			return nil, ctx.Err()
		case <-time.After(100 * time.Millisecond):
			finalStatus, err := mbs.GetBuildStatus(ctx, buildID)
			if err != nil {
				fmt.Printf("DEBUG: Error getting build status for %s: %v\n", buildID, err)
				return nil, err
			}

			fmt.Printf("DEBUG: Build %s status: %s, progress: %.1f\n", buildID, finalStatus.Status, finalStatus.Progress)

			if finalStatus.Status == "completed" {
				fmt.Printf("DEBUG: Build %s completed, breaking loop\n", buildID)
				goto buildComplete
			} else if finalStatus.Status == "failed" {
				fmt.Printf("DEBUG: Build %s failed: %s\n", buildID, finalStatus.ErrorReason)
				return nil, fmt.Errorf("build failed: %s", finalStatus.ErrorReason)
			}
			// Continue polling if status is "pending" or "running"
		}
	}

buildComplete:
	fmt.Printf("DEBUG: Reached buildComplete label for build %s\n", buildID)

	finalStatus, err := mbs.GetBuildStatus(ctx, buildID)
	if err != nil {
		fmt.Printf("DEBUG: Error getting final status for build %s: %v\n", buildID, err)
		return nil, err
	}

	fmt.Printf("DEBUG: Creating manifest for build %s\n", buildID)

	// Create deterministic digest based on image name to ensure consistency
	hash := sha256.Sum256([]byte(request.ImageName))
	layerDigest := fmt.Sprintf("sha256:%x", hash)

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
				Size:      10 * 1024 * 1024,
				Digest:    layerDigest,
			},
		},
	}

	result := &BuildResult{
		BuildID:   buildID,
		ImageName: request.ImageName,
		Tag:       request.Tag,
		Digest:    layerDigest, // Use same deterministic digest
		Manifest:  manifest,
		BuildTime: time.Since(finalStatus.StartTime),
		ImageSize: 10 * 1024 * 1024,
	}

	fmt.Printf("DEBUG: Build %s returning successful result\n", buildID)
	return result, nil
}

func (mbs *MockBuildService) GetBuildStatus(ctx context.Context, buildID string) (*BuildStatus, error) {
	mbs.mu.RLock()
	defer mbs.mu.RUnlock()

	status, exists := mbs.builds[buildID]
	if !exists {
		return nil, fmt.Errorf("build not found: %s", buildID)
	}

	statusCopy := *status
	return &statusCopy, nil
}

func (mbs *MockBuildService) CancelBuild(ctx context.Context, buildID string) error {
	mbs.mu.Lock()
	defer mbs.mu.Unlock()

	status, exists := mbs.builds[buildID]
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

func (mbs *MockBuildService) simulateBuild(ctx context.Context, buildID string, request *BuildRequest) {
	phases := []struct {
		name     string
		duration time.Duration
		progress float64
	}{
		{"Starting build", 200 * time.Millisecond, 0.1},
		{"Pulling base image", 500 * time.Millisecond, 0.3},
		{"Installing packages", 800 * time.Millisecond, 0.7},
		{"Finalizing image", 300 * time.Millisecond, 0.9},
		{"Pushing to registry", 200 * time.Millisecond, 1.0},
	}

	mbs.mu.Lock()
	status := mbs.builds[buildID]
	status.Status = "running"
	status.Message = "Build started"
	mbs.mu.Unlock()

	for _, phase := range phases {
		select {
		case <-ctx.Done():
			mbs.mu.Lock()
			status.Status = "failed"
			now := time.Now()
			status.EndTime = &now
			status.ErrorReason = "Build cancelled due to context cancellation"
			status.Message = "Build cancelled"
			mbs.mu.Unlock()
			return
		case <-time.After(phase.duration):
			mbs.mu.Lock()
			status.Progress = phase.progress
			status.Message = phase.name
			mbs.mu.Unlock()
		}
	}

	if mbs.shouldFail() {
		mbs.mu.Lock()
		status.Status = "failed"
		now := time.Now()
		status.EndTime = &now
		status.ErrorReason = "Simulated build failure"
		status.Message = "Build failed"
		mbs.mu.Unlock()
		return
	}

	mbs.mu.Lock()
	status.Status = "completed"
	now := time.Now()
	status.EndTime = &now
	status.Message = "Build completed successfully"
	mbs.mu.Unlock()
}

func (mbs *MockBuildService) validateBuildRequest(request *BuildRequest) error {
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

	return nil
}

func (mbs *MockBuildService) shouldFail() bool {
	if mbs.failureRate <= 0 {
		return false
	}

	return time.Now().UnixNano()%100 < int64(mbs.failureRate*100)
}

func (mbs *MockBuildService) SetBuildDelay(delay time.Duration) {
	mbs.mu.Lock()
	defer mbs.mu.Unlock()
	mbs.buildDelay = delay
}

func (mbs *MockBuildService) SetFailureRate(rate float64) {
	mbs.mu.Lock()
	defer mbs.mu.Unlock()
	mbs.failureRate = rate
}

func (mbs *MockBuildService) GetActiveBuilds() []string {
	mbs.mu.RLock()
	defer mbs.mu.RUnlock()

	var activeBuilds []string
	for buildID, status := range mbs.builds {
		if status.Status == "pending" || status.Status == "running" {
			activeBuilds = append(activeBuilds, buildID)
		}
	}
	return activeBuilds
}

func (mbs *MockBuildService) ClearCompleteBuilds() {
	mbs.mu.Lock()
	defer mbs.mu.Unlock()

	for buildID, status := range mbs.builds {
		if status.Status == "completed" || status.Status == "failed" {
			delete(mbs.builds, buildID)
		}
	}
}