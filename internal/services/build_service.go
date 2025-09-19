package services

import (
	"context"
	"fmt"
	"io"
	"time"

	"on-demand-container-registry/internal/models"
)

// BuildService defines the interface for building container images
type BuildService interface {
	// BuildImage starts building an image for the given request
	BuildImage(ctx context.Context, request *models.ImageRequest) (*models.BuildJob, error)

	// GetBuildStatus returns the current status of a build job
	GetBuildStatus(ctx context.Context, buildID string) (*models.BuildJob, error)

	// CancelBuild cancels a running build job
	CancelBuild(ctx context.Context, buildID string) error

	// ListBuilds returns a list of build jobs with optional filtering
	ListBuilds(ctx context.Context, filter *BuildFilter) ([]*models.BuildJob, error)

	// GetBuildLogs returns the logs for a build job
	GetBuildLogs(ctx context.Context, buildID string, follow bool) (io.ReadCloser, error)

	// RetryBuild retries a failed build job
	RetryBuild(ctx context.Context, buildID string) (*models.BuildJob, error)

	// HealthCheck performs a health check on the build service
	HealthCheck(ctx context.Context) (*BuildServiceHealth, error)

	// GetCapabilities returns the capabilities of the build service
	GetCapabilities() *BuildCapabilities
}

// BuildFilter contains filtering options for listing builds
type BuildFilter struct {
	// Filter by image name
	ImageName string `json:"image_name,omitempty"`

	// Filter by status
	Status models.BuildStatus `json:"status,omitempty"`

	// Filter by distribution
	Distribution string `json:"distribution,omitempty"`

	// Filter by build method
	BuildMethod string `json:"build_method,omitempty"`

	// Filter builds created after this time
	CreatedAfter *time.Time `json:"created_after,omitempty"`

	// Filter builds created before this time
	CreatedBefore *time.Time `json:"created_before,omitempty"`

	// Limit number of results
	Limit int `json:"limit,omitempty"`

	// Offset for pagination
	Offset int `json:"offset,omitempty"`

	// Sort order (created_at, status, name)
	SortBy string `json:"sort_by,omitempty"`

	// Sort direction (asc, desc)
	SortOrder string `json:"sort_order,omitempty"`
}

// BuildServiceHealth represents the health status of the build service
type BuildServiceHealth struct {
	// Whether the build service is healthy
	Healthy bool `json:"healthy"`

	// Status message
	Status string `json:"status"`

	// Number of active builds
	ActiveBuilds int `json:"active_builds"`

	// Number of queued builds
	QueuedBuilds int `json:"queued_builds"`

	// Available build capacity
	AvailableCapacity int `json:"available_capacity"`

	// Response time for the health check
	ResponseTime time.Duration `json:"response_time"`

	// Last successful check time
	LastCheck time.Time `json:"last_check"`

	// Error message if unhealthy
	Error string `json:"error,omitempty"`

	// Builder information
	Builders []*BuilderStatus `json:"builders,omitempty"`

	// Additional details
	Details map[string]interface{} `json:"details,omitempty"`
}

// BuilderStatus represents the status of an individual builder
type BuilderStatus struct {
	// Builder identifier
	ID string `json:"id"`

	// Builder name
	Name string `json:"name"`

	// Builder type (docker, buildkit, etc.)
	Type string `json:"type"`

	// Whether the builder is healthy
	Healthy bool `json:"healthy"`

	// Current status
	Status string `json:"status"`

	// Number of builds currently running on this builder
	ActiveBuilds int `json:"active_builds"`

	// Maximum concurrent builds for this builder
	MaxConcurrentBuilds int `json:"max_concurrent_builds"`

	// Builder version
	Version string `json:"version,omitempty"`

	// Last activity time
	LastActivity time.Time `json:"last_activity"`

	// Error message if unhealthy
	Error string `json:"error,omitempty"`
}

// BuildCapabilities represents the capabilities of the build service
type BuildCapabilities struct {
	// Supported build methods
	SupportedMethods []string `json:"supported_methods"`

	// Supported distributions
	SupportedDistributions []string `json:"supported_distributions"`

	// Supported architectures
	SupportedArchitectures []string `json:"supported_architectures"`

	// Supported package managers
	SupportedPackageManagers []string `json:"supported_package_managers"`

	// Maximum concurrent builds
	MaxConcurrentBuilds int `json:"max_concurrent_builds"`

	// Maximum build timeout
	MaxBuildTimeout time.Duration `json:"max_build_timeout"`

	// Maximum number of packages per image
	MaxPackagesPerImage int `json:"max_packages_per_image"`

	// Cache capabilities
	CacheSupported bool `json:"cache_supported"`

	// Multi-platform build support
	MultiPlatformSupported bool `json:"multi_platform_supported"`

	// Custom Dockerfile support
	CustomDockerfileSupported bool `json:"custom_dockerfile_supported"`

	// Build secrets support
	BuildSecretsSupported bool `json:"build_secrets_supported"`

	// Available builders
	AvailableBuilders []*BuilderInfo `json:"available_builders"`
}

// BuilderInfo contains information about a builder
type BuilderInfo struct {
	// Builder identifier
	ID string `json:"id"`

	// Builder name
	Name string `json:"name"`

	// Builder type
	Type string `json:"type"`

	// Builder version
	Version string `json:"version"`

	// Supported platforms
	SupportedPlatforms []string `json:"supported_platforms"`

	// Builder configuration
	Configuration map[string]interface{} `json:"configuration,omitempty"`
}

// BuildEvent represents an event in the build process
type BuildEvent struct {
	// Event ID
	ID string `json:"id"`

	// Build job ID
	BuildID string `json:"build_id"`

	// Event type (started, progress, completed, failed, etc.)
	Type BuildEventType `json:"type"`

	// Event timestamp
	Timestamp time.Time `json:"timestamp"`

	// Event message
	Message string `json:"message"`

	// Event data
	Data map[string]interface{} `json:"data,omitempty"`

	// Progress information (if applicable)
	Progress *BuildProgress `json:"progress,omitempty"`
}

// BuildEventType represents the type of build event
type BuildEventType string

const (
	BuildEventTypeStarted   BuildEventType = "started"
	BuildEventTypeProgress  BuildEventType = "progress"
	BuildEventTypeCompleted BuildEventType = "completed"
	BuildEventTypeFailed    BuildEventType = "failed"
	BuildEventTypeCancelled BuildEventType = "cancelled"
	BuildEventTypeTimeout   BuildEventType = "timeout"
	BuildEventTypeLog       BuildEventType = "log"
	BuildEventTypeArtifact  BuildEventType = "artifact"
)

// BuildProgress represents build progress information
type BuildProgress struct {
	// Current step
	CurrentStep int `json:"current_step"`

	// Total steps
	TotalSteps int `json:"total_steps"`

	// Overall progress (0.0 to 1.0)
	Progress float64 `json:"progress"`

	// Current step description
	StepDescription string `json:"step_description"`

	// Estimated time remaining
	EstimatedTimeRemaining time.Duration `json:"estimated_time_remaining,omitempty"`

	// Bytes transferred (for downloads/uploads)
	BytesTransferred int64 `json:"bytes_transferred,omitempty"`

	// Total bytes (for downloads/uploads)
	TotalBytes int64 `json:"total_bytes,omitempty"`
}

// BuildContext represents the context for a build operation
type BuildContext struct {
	// Image request
	ImageRequest *models.ImageRequest `json:"image_request"`

	// Build configuration
	BuildConfig *models.BuildConfig `json:"build_config"`

	// Target platform
	Platform string `json:"platform"`

	// Build arguments
	BuildArgs map[string]string `json:"build_args,omitempty"`

	// Environment variables
	Environment map[string]string `json:"environment,omitempty"`

	// Labels to apply to the image
	Labels map[string]string `json:"labels,omitempty"`

	// Cache settings
	CacheFrom []string `json:"cache_from,omitempty"`
	CacheTo   []string `json:"cache_to,omitempty"`

	// Registry settings for pushing
	PushRegistry   string `json:"push_registry,omitempty"`
	PushRepository string `json:"push_repository,omitempty"`

	// Build secrets
	Secrets map[string]string `json:"secrets,omitempty"`

	// Custom Dockerfile content
	DockerfileContent string `json:"dockerfile_content,omitempty"`
}

// BuildResult represents the result of a build operation
type BuildResult struct {
	// Build job reference
	BuildJob *models.BuildJob `json:"build_job"`

	// Built image information
	Image *models.ContainerImage `json:"image,omitempty"`

	// Build artifacts
	Artifacts []*models.BuildArtifact `json:"artifacts,omitempty"`

	// Build metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// Build metrics
	Metrics *BuildMetrics `json:"metrics,omitempty"`
}

// BuildMetrics contains metrics about a build
type BuildMetrics struct {
	// Build duration
	Duration time.Duration `json:"duration"`

	// Queue time
	QueueTime time.Duration `json:"queue_time"`

	// CPU time used
	CPUTime time.Duration `json:"cpu_time"`

	// Memory usage (peak)
	MemoryUsage int64 `json:"memory_usage"`

	// Disk usage
	DiskUsage int64 `json:"disk_usage"`

	// Network usage
	NetworkUsage int64 `json:"network_usage"`

	// Cache hit rate
	CacheHitRate float64 `json:"cache_hit_rate"`

	// Number of layers
	LayerCount int `json:"layer_count"`

	// Final image size
	ImageSize int64 `json:"image_size"`
}

// BuildServiceError represents an error from the build service
type BuildServiceError struct {
	// Build ID (if applicable)
	BuildID string `json:"build_id,omitempty"`

	// Error code
	Code string `json:"code"`

	// Error message
	Message string `json:"message"`

	// Error category
	Category string `json:"category"`

	// Underlying error
	Cause error `json:"-"`

	// Whether the error is retryable
	Retryable bool `json:"retryable"`

	// Error timestamp
	Timestamp time.Time `json:"timestamp"`

	// Additional context
	Context map[string]interface{} `json:"context,omitempty"`
}

// Error implements the error interface
func (e *BuildServiceError) Error() string {
	if e.BuildID != "" {
		return fmt.Sprintf("build %s: %s: %s", e.BuildID, e.Code, e.Message)
	}
	return fmt.Sprintf("build service: %s: %s", e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *BuildServiceError) Unwrap() error {
	return e.Cause
}

// NewBuildServiceError creates a new BuildServiceError
func NewBuildServiceError(buildID, code, message, category string, cause error, retryable bool) *BuildServiceError {
	return &BuildServiceError{
		BuildID:   buildID,
		Code:      code,
		Message:   message,
		Category:  category,
		Cause:     cause,
		Retryable: retryable,
		Timestamp: time.Now(),
		Context:   make(map[string]interface{}),
	}
}

// IsRetryable returns true if the build can be retried
func (e *BuildServiceError) IsRetryable() bool {
	return e.Retryable
}

// SetContext sets context information for the error
func (e *BuildServiceError) SetContext(key string, value interface{}) {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	e.Context[key] = value
}

// GetContext gets context information from the error
func (e *BuildServiceError) GetContext(key string) (interface{}, bool) {
	if e.Context == nil {
		return nil, false
	}
	value, exists := e.Context[key]
	return value, exists
}

// NewBuildFilter creates a new BuildFilter with default values
func NewBuildFilter() *BuildFilter {
	return &BuildFilter{
		Limit:     100,
		Offset:    0,
		SortBy:    "created_at",
		SortOrder: "desc",
	}
}

// SetImageName sets the image name filter
func (f *BuildFilter) SetImageName(name string) *BuildFilter {
	f.ImageName = name
	return f
}

// SetStatus sets the status filter
func (f *BuildFilter) SetStatus(status models.BuildStatus) *BuildFilter {
	f.Status = status
	return f
}

// SetDistribution sets the distribution filter
func (f *BuildFilter) SetDistribution(distribution string) *BuildFilter {
	f.Distribution = distribution
	return f
}

// SetLimit sets the limit for results
func (f *BuildFilter) SetLimit(limit int) *BuildFilter {
	f.Limit = limit
	return f
}

// SetOffset sets the offset for pagination
func (f *BuildFilter) SetOffset(offset int) *BuildFilter {
	f.Offset = offset
	return f
}

// SetTimeRange sets the time range filter
func (f *BuildFilter) SetTimeRange(after, before *time.Time) *BuildFilter {
	f.CreatedAfter = after
	f.CreatedBefore = before
	return f
}

// NewBuildContext creates a new BuildContext
func NewBuildContext(imageRequest *models.ImageRequest) *BuildContext {
	return &BuildContext{
		ImageRequest: imageRequest,
		Platform:     "linux/amd64", // Default platform
		BuildArgs:    make(map[string]string),
		Environment:  make(map[string]string),
		Labels:       make(map[string]string),
		Secrets:      make(map[string]string),
	}
}

// SetPlatform sets the target platform
func (c *BuildContext) SetPlatform(platform string) *BuildContext {
	c.Platform = platform
	return c
}

// SetBuildArg sets a build argument
func (c *BuildContext) SetBuildArg(key, value string) *BuildContext {
	if c.BuildArgs == nil {
		c.BuildArgs = make(map[string]string)
	}
	c.BuildArgs[key] = value
	return c
}

// SetEnvironment sets an environment variable
func (c *BuildContext) SetEnvironment(key, value string) *BuildContext {
	if c.Environment == nil {
		c.Environment = make(map[string]string)
	}
	c.Environment[key] = value
	return c
}

// SetLabel sets a label
func (c *BuildContext) SetLabel(key, value string) *BuildContext {
	if c.Labels == nil {
		c.Labels = make(map[string]string)
	}
	c.Labels[key] = value
	return c
}

// SetSecret sets a build secret
func (c *BuildContext) SetSecret(key, value string) *BuildContext {
	if c.Secrets == nil {
		c.Secrets = make(map[string]string)
	}
	c.Secrets[key] = value
	return c
}