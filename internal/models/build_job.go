package models

import (
	"fmt"
	"time"
)

// BuildJob represents a container image build job
type BuildJob struct {
	// Unique identifier for the build job
	ID string `json:"id"`

	// Image request that triggered this build
	ImageRequest *ImageRequest `json:"image_request"`

	// Build status
	Status BuildStatus `json:"status"`

	// Build progress (0.0 to 1.0)
	Progress float64 `json:"progress"`

	// Human-readable status message
	Message string `json:"message"`

	// Build method used
	BuildMethod string `json:"build_method"`

	// Builder service identifier
	Builder string `json:"builder"`

	// Build configuration
	BuildConfig *BuildConfig `json:"build_config,omitempty"`

	// Build logs
	BuildLogs []string `json:"build_logs,omitempty"`

	// Build artifacts
	Artifacts []*BuildArtifact `json:"artifacts,omitempty"`

	// Error information
	Error *BuildError `json:"error,omitempty"`

	// Timestamps
	CreatedAt   time.Time  `json:"created_at"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// Retry information
	RetryCount    int           `json:"retry_count"`
	MaxRetries    int           `json:"max_retries"`
	NextRetryAt   *time.Time    `json:"next_retry_at,omitempty"`
	RetryInterval time.Duration `json:"retry_interval"`

	// Priority (higher numbers = higher priority)
	Priority int `json:"priority"`

	// Timeout configuration
	Timeout time.Duration `json:"timeout"`

	// Labels for categorization and filtering
	Labels map[string]string `json:"labels,omitempty"`
}

// BuildStatus represents the status of a build job
type BuildStatus string

const (
	BuildStatusPending   BuildStatus = "pending"
	BuildStatusQueued    BuildStatus = "queued"
	BuildStatusRunning   BuildStatus = "running"
	BuildStatusCompleted BuildStatus = "completed"
	BuildStatusFailed    BuildStatus = "failed"
	BuildStatusCancelled BuildStatus = "cancelled"
	BuildStatusTimeout   BuildStatus = "timeout"
)

// BuildConfig contains configuration for the build process
type BuildConfig struct {
	// Base distribution information
	Distribution string `json:"distribution"`

	// Package manager to use
	PackageManager string `json:"package_manager"`

	// Packages to install
	Packages []string `json:"packages"`

	// Build arguments
	BuildArgs map[string]string `json:"build_args,omitempty"`

	// Environment variables
	Environment map[string]string `json:"environment,omitempty"`

	// Custom Dockerfile content (if any)
	DockerfileContent string `json:"dockerfile_content,omitempty"`

	// Build context settings
	ContextPath string `json:"context_path,omitempty"`

	// Target architecture
	TargetArchitecture string `json:"target_architecture"`

	// Target platform
	TargetPlatform string `json:"target_platform"`

	// Cache settings
	UseCache bool `json:"use_cache"`
	CacheFrom []string `json:"cache_from,omitempty"`

	// Registry settings for pushing
	PushRegistry string `json:"push_registry,omitempty"`
	PushRepository string `json:"push_repository,omitempty"`
}

// BuildArtifact represents an artifact produced by the build
type BuildArtifact struct {
	// Artifact type (e.g., "image", "log", "manifest")
	Type string `json:"type"`

	// Artifact name/identifier
	Name string `json:"name"`

	// Artifact location/URL
	Location string `json:"location"`

	// Artifact size in bytes
	Size int64 `json:"size"`

	// Artifact digest/hash
	Digest string `json:"digest,omitempty"`

	// Content type
	ContentType string `json:"content_type,omitempty"`

	// Creation timestamp
	CreatedAt time.Time `json:"created_at"`
}

// BuildError contains detailed error information
type BuildError struct {
	// Error code
	Code string `json:"code"`

	// Human-readable error message
	Message string `json:"message"`

	// Detailed error description
	Details string `json:"details,omitempty"`

	// Error category
	Category string `json:"category"`

	// Whether the error is retryable
	Retryable bool `json:"retryable"`

	// Timestamp when error occurred
	OccurredAt time.Time `json:"occurred_at"`

	// Stack trace or additional debug info
	DebugInfo string `json:"debug_info,omitempty"`
}

// NewBuildJob creates a new build job for an image request
func NewBuildJob(imageRequest *ImageRequest, buildMethod string) *BuildJob {
	now := time.Now()

	return &BuildJob{
		ID:            generateBuildJobID(imageRequest),
		ImageRequest:  imageRequest,
		Status:        BuildStatusPending,
		Progress:      0.0,
		Message:       "Build job created",
		BuildMethod:   buildMethod,
		CreatedAt:     now,
		UpdatedAt:     now,
		RetryCount:    0,
		MaxRetries:    3,
		RetryInterval: 5 * time.Minute,
		Priority:      0,
		Timeout:       30 * time.Minute,
		Labels:        make(map[string]string),
		BuildLogs:     make([]string, 0),
		Artifacts:     make([]*BuildArtifact, 0),
	}
}

// generateBuildJobID creates a unique ID for the build job
func generateBuildJobID(imageRequest *ImageRequest) string {
	timestamp := time.Now().Unix()
	return fmt.Sprintf("build-%s-%s-%d",
		imageRequest.NormalizedName,
		imageRequest.Tag,
		timestamp)
}

// IsActive returns true if the build job is currently active
func (b *BuildJob) IsActive() bool {
	return b.Status == BuildStatusPending ||
		   b.Status == BuildStatusQueued ||
		   b.Status == BuildStatusRunning
}

// IsCompleted returns true if the build job has finished (success or failure)
func (b *BuildJob) IsCompleted() bool {
	return b.Status == BuildStatusCompleted ||
		   b.Status == BuildStatusFailed ||
		   b.Status == BuildStatusCancelled ||
		   b.Status == BuildStatusTimeout
}

// IsSuccessful returns true if the build completed successfully
func (b *BuildJob) IsSuccessful() bool {
	return b.Status == BuildStatusCompleted
}

// IsFailed returns true if the build failed
func (b *BuildJob) IsFailed() bool {
	return b.Status == BuildStatusFailed ||
		   b.Status == BuildStatusTimeout
}

// CanRetry returns true if the build job can be retried
func (b *BuildJob) CanRetry() bool {
	return b.IsFailed() &&
		   b.RetryCount < b.MaxRetries &&
		   (b.Error == nil || b.Error.Retryable)
}

// UpdateStatus updates the build status and timestamps
func (b *BuildJob) UpdateStatus(status BuildStatus, message string) {
	b.Status = status
	b.Message = message
	b.UpdatedAt = time.Now()

	switch status {
	case BuildStatusRunning:
		if b.StartedAt == nil {
			now := time.Now()
			b.StartedAt = &now
		}
	case BuildStatusCompleted, BuildStatusFailed, BuildStatusCancelled, BuildStatusTimeout:
		if b.CompletedAt == nil {
			now := time.Now()
			b.CompletedAt = &now
		}
	}
}

// UpdateProgress updates the build progress
func (b *BuildJob) UpdateProgress(progress float64, message string) {
	if progress < 0.0 {
		progress = 0.0
	}
	if progress > 1.0 {
		progress = 1.0
	}

	b.Progress = progress
	b.Message = message
	b.UpdatedAt = time.Now()
}

// AddLog adds a log entry to the build
func (b *BuildJob) AddLog(logEntry string) {
	b.BuildLogs = append(b.BuildLogs, logEntry)
	b.UpdatedAt = time.Now()
}

// AddArtifact adds a build artifact
func (b *BuildJob) AddArtifact(artifact *BuildArtifact) {
	b.Artifacts = append(b.Artifacts, artifact)
	b.UpdatedAt = time.Now()
}

// SetError sets the error information for the build
func (b *BuildJob) SetError(code, message, category string, retryable bool) {
	b.Error = &BuildError{
		Code:       code,
		Message:    message,
		Category:   category,
		Retryable:  retryable,
		OccurredAt: time.Now(),
	}
	b.UpdatedAt = time.Now()
}

// SetDetailedError sets detailed error information
func (b *BuildJob) SetDetailedError(err *BuildError) {
	b.Error = err
	b.UpdatedAt = time.Now()
}

// MarkForRetry marks the build job for retry
func (b *BuildJob) MarkForRetry() {
	if b.CanRetry() {
		b.RetryCount++
		nextRetry := time.Now().Add(b.RetryInterval)
		b.NextRetryAt = &nextRetry
		b.Status = BuildStatusPending
		b.Message = fmt.Sprintf("Scheduled for retry (attempt %d/%d)", b.RetryCount+1, b.MaxRetries+1)
		b.UpdatedAt = time.Now()
	}
}

// GetDuration returns the duration of the build job
func (b *BuildJob) GetDuration() time.Duration {
	if b.StartedAt == nil {
		return 0
	}

	endTime := time.Now()
	if b.CompletedAt != nil {
		endTime = *b.CompletedAt
	}

	return endTime.Sub(*b.StartedAt)
}

// IsTimedOut returns true if the build has exceeded its timeout
func (b *BuildJob) IsTimedOut() bool {
	if b.StartedAt == nil || b.IsCompleted() {
		return false
	}

	return time.Since(*b.StartedAt) > b.Timeout
}

// SetLabel sets a label on the build job
func (b *BuildJob) SetLabel(key, value string) {
	if b.Labels == nil {
		b.Labels = make(map[string]string)
	}
	b.Labels[key] = value
	b.UpdatedAt = time.Now()
}

// GetCacheKey returns a cache key for this build job
func (b *BuildJob) GetCacheKey() string {
	return fmt.Sprintf("build-%s", b.ImageRequest.GetCacheKey())
}

// String returns a string representation of the build job
func (b *BuildJob) String() string {
	duration := b.GetDuration()
	if duration > 0 {
		return fmt.Sprintf("BuildJob[%s] %s:%s %s (%.1f%%) %v",
			b.ID,
			b.ImageRequest.NormalizedName,
			b.ImageRequest.Tag,
			b.Status,
			b.Progress*100,
			duration)
	}

	return fmt.Sprintf("BuildJob[%s] %s:%s %s (%.1f%%)",
		b.ID,
		b.ImageRequest.NormalizedName,
		b.ImageRequest.Tag,
		b.Status,
		b.Progress*100)
}