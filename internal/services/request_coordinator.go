package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"on-demand-container-registry/internal/models"
)

// RequestCoordinator defines the interface for coordinating concurrent requests
type RequestCoordinator interface {
	// CoordinateRequest coordinates a request, potentially deduplicating with ongoing requests
	CoordinateRequest(ctx context.Context, request *CoordinatedRequest) (*CoordinationResult, error)

	// GetActiveRequests returns currently active coordinated requests
	GetActiveRequests(ctx context.Context) ([]*ActiveRequest, error)

	// CancelRequest cancels a coordinated request
	CancelRequest(ctx context.Context, requestID string) error

	// HealthCheck returns the health status of the coordinator
	HealthCheck(ctx context.Context) (*CoordinatorHealth, error)

	// GetMetrics returns coordination metrics
	GetMetrics(ctx context.Context) (*CoordinationMetrics, error)
}

// CoordinatedRequest represents a request to be coordinated
type CoordinatedRequest struct {
	// Unique request ID
	ID string `json:"id"`

	// Image request details
	ImageRequest *models.ImageRequest `json:"image_request"`

	// Request type (manifest, blob, tags, etc.)
	RequestType RequestType `json:"request_type"`

	// Request parameters
	Parameters map[string]interface{} `json:"parameters,omitempty"`

	// Client information
	ClientInfo *ClientInfo `json:"client_info,omitempty"`

	// Request timeout
	Timeout time.Duration `json:"timeout"`

	// Request priority
	Priority int `json:"priority"`

	// Request context
	Context context.Context `json:"-"`

	// Request timestamp
	Timestamp time.Time `json:"timestamp"`
}

// RequestType represents the type of request being coordinated
type RequestType string

const (
	RequestTypeManifest RequestType = "manifest"
	RequestTypeBlob     RequestType = "blob"
	RequestTypeTags     RequestType = "tags"
	RequestTypeBuild    RequestType = "build"
)

// ClientInfo contains information about the requesting client
type ClientInfo struct {
	// Client IP address
	IPAddress string `json:"ip_address"`

	// User agent string
	UserAgent string `json:"user_agent"`

	// Client ID (if authenticated)
	ClientID string `json:"client_id,omitempty"`

	// Request headers
	Headers map[string]string `json:"headers,omitempty"`
}

// CoordinationResult represents the result of request coordination
type CoordinationResult struct {
	// Result type
	Type CoordinationResultType `json:"type"`

	// Request ID
	RequestID string `json:"request_id"`

	// Whether this request was deduplicated with an existing request
	Deduplicated bool `json:"deduplicated"`

	// ID of the coordinating request (if deduplicated)
	CoordinatingRequestID string `json:"coordinating_request_id,omitempty"`

	// Result data (depends on request type)
	Data interface{} `json:"data,omitempty"`

	// Response headers to set
	ResponseHeaders map[string]string `json:"response_headers,omitempty"`

	// HTTP status code
	StatusCode int `json:"status_code"`

	// Processing time
	ProcessingTime time.Duration `json:"processing_time"`

	// Whether the result should be cached
	Cacheable bool `json:"cacheable"`

	// Cache TTL (if cacheable)
	CacheTTL time.Duration `json:"cache_ttl,omitempty"`

	// Metrics for this coordination
	Metrics *RequestMetrics `json:"metrics,omitempty"`
}

// CoordinationResultType represents the type of coordination result
type CoordinationResultType string

const (
	CoordinationResultTypeCompleted  CoordinationResultType = "completed"
	CoordinationResultTypeInProgress CoordinationResultType = "in_progress"
	CoordinationResultTypeFailed     CoordinationResultType = "failed"
	CoordinationResultTypeCancelled  CoordinationResultType = "cancelled"
)

// ActiveRequest represents an active coordinated request
type ActiveRequest struct {
	// Request details
	Request *CoordinatedRequest `json:"request"`

	// Current status
	Status RequestStatus `json:"status"`

	// Number of clients waiting for this request
	WaitingClients int `json:"waiting_clients"`

	// Start time
	StartTime time.Time `json:"start_time"`

	// Expected completion time
	ExpectedCompletion time.Time `json:"expected_completion,omitempty"`

	// Progress information
	Progress *RequestProgress `json:"progress,omitempty"`

	// Error information (if failed)
	Error *CoordinationError `json:"error,omitempty"`
}

// RequestStatus represents the status of a coordinated request
type RequestStatus string

const (
	RequestStatusPending    RequestStatus = "pending"
	RequestStatusProcessing RequestStatus = "processing"
	RequestStatusCompleted  RequestStatus = "completed"
	RequestStatusFailed     RequestStatus = "failed"
	RequestStatusCancelled  RequestStatus = "cancelled"
)

// RequestProgress represents progress information for a request
type RequestProgress struct {
	// Current step
	CurrentStep string `json:"current_step"`

	// Progress percentage (0.0 to 1.0)
	Progress float64 `json:"progress"`

	// Estimated time remaining
	EstimatedTimeRemaining time.Duration `json:"estimated_time_remaining,omitempty"`

	// Additional progress details
	Details map[string]interface{} `json:"details,omitempty"`
}

// CoordinatorHealth represents the health status of the coordinator
type CoordinatorHealth struct {
	// Whether the coordinator is healthy
	Healthy bool `json:"healthy"`

	// Status message
	Status string `json:"status"`

	// Number of active requests
	ActiveRequests int `json:"active_requests"`

	// Number of waiting clients
	WaitingClients int `json:"waiting_clients"`

	// Coordinator uptime
	Uptime time.Duration `json:"uptime"`

	// Last check time
	LastCheck time.Time `json:"last_check"`

	// Error message (if unhealthy)
	Error string `json:"error,omitempty"`

	// Additional health details
	Details map[string]interface{} `json:"details,omitempty"`
}

// CoordinationMetrics represents metrics for the coordinator
type CoordinationMetrics struct {
	// Total requests coordinated
	TotalRequests int64 `json:"total_requests"`

	// Number of deduplicated requests
	DeduplicatedRequests int64 `json:"deduplicated_requests"`

	// Deduplication rate
	DeduplicationRate float64 `json:"deduplication_rate"`

	// Average request processing time
	AverageProcessingTime time.Duration `json:"average_processing_time"`

	// Request rates
	RequestRates *RequestRates `json:"request_rates"`

	// Request type breakdown
	RequestsByType map[RequestType]int64 `json:"requests_by_type"`

	// Status code breakdown
	ResponsesByStatus map[int]int64 `json:"responses_by_status"`

	// Current load
	CurrentLoad *LoadMetrics `json:"current_load"`

	// Metrics timestamp
	Timestamp time.Time `json:"timestamp"`
}

// RequestRates represents request rate metrics
type RequestRates struct {
	// Requests per second (current)
	Current float64 `json:"current"`

	// Average over last minute
	LastMinute float64 `json:"last_minute"`

	// Average over last hour
	LastHour float64 `json:"last_hour"`

	// Peak rate
	Peak float64 `json:"peak"`

	// Peak timestamp
	PeakTimestamp time.Time `json:"peak_timestamp"`
}

// LoadMetrics represents current load metrics
type LoadMetrics struct {
	// Active requests
	ActiveRequests int `json:"active_requests"`

	// Queue depth
	QueueDepth int `json:"queue_depth"`

	// CPU usage percentage
	CPUUsage float64 `json:"cpu_usage"`

	// Memory usage in bytes
	MemoryUsage int64 `json:"memory_usage"`

	// Goroutine count
	GoroutineCount int `json:"goroutine_count"`
}

// RequestMetrics represents metrics for an individual request
type RequestMetrics struct {
	// Request ID
	RequestID string `json:"request_id"`

	// Queue time
	QueueTime time.Duration `json:"queue_time"`

	// Processing time
	ProcessingTime time.Duration `json:"processing_time"`

	// Total time
	TotalTime time.Duration `json:"total_time"`

	// Number of clients served
	ClientsServed int `json:"clients_served"`

	// Bytes transferred
	BytesTransferred int64 `json:"bytes_transferred"`

	// Cache hit/miss
	CacheHit bool `json:"cache_hit"`
}

// CoordinationError represents an error in request coordination
type CoordinationError struct {
	// Error code
	Code string `json:"code"`

	// Error message
	Message string `json:"message"`

	// Error category
	Category string `json:"category"`

	// Whether the error is retryable
	Retryable bool `json:"retryable"`

	// Error timestamp
	Timestamp time.Time `json:"timestamp"`

	// Additional error context
	Context map[string]interface{} `json:"context,omitempty"`
}

// DefaultRequestCoordinator implements the RequestCoordinator interface
type DefaultRequestCoordinator struct {
	// Mutex for thread safety
	mu sync.RWMutex

	// Active requests map
	activeRequests map[string]*coordinatedRequestState

	// Request metrics
	metrics *CoordinationMetrics

	// Configuration
	config *CoordinatorConfig

	// Start time for uptime calculation
	startTime time.Time
}

// coordinatedRequestState represents the internal state of a coordinated request
type coordinatedRequestState struct {
	// Request details
	request *CoordinatedRequest

	// Current status
	status RequestStatus

	// Result channel
	resultChan chan *CoordinationResult

	// Error channel
	errorChan chan error

	// List of waiting clients
	waitingClients []context.Context

	// Cancellation function
	cancelFunc context.CancelFunc

	// Progress information
	progress *RequestProgress

	// Start time
	startTime time.Time

	// Metrics
	metrics *RequestMetrics
}

// CoordinatorConfig contains configuration for the coordinator
type CoordinatorConfig struct {
	// Maximum number of concurrent requests
	MaxConcurrentRequests int `json:"max_concurrent_requests"`

	// Default request timeout
	DefaultTimeout time.Duration `json:"default_timeout"`

	// Maximum request timeout
	MaxTimeout time.Duration `json:"max_timeout"`

	// Request cleanup interval
	CleanupInterval time.Duration `json:"cleanup_interval"`

	// Metrics collection interval
	MetricsInterval time.Duration `json:"metrics_interval"`

	// Whether to enable request deduplication
	DeduplicationEnabled bool `json:"deduplication_enabled"`
}

// NewDefaultRequestCoordinator creates a new DefaultRequestCoordinator
func NewDefaultRequestCoordinator(config *CoordinatorConfig) *DefaultRequestCoordinator {
	if config == nil {
		config = &CoordinatorConfig{
			MaxConcurrentRequests: 100,
			DefaultTimeout:        30 * time.Second,
			MaxTimeout:            5 * time.Minute,
			CleanupInterval:       1 * time.Minute,
			MetricsInterval:       10 * time.Second,
			DeduplicationEnabled:  true,
		}
	}

	coordinator := &DefaultRequestCoordinator{
		activeRequests: make(map[string]*coordinatedRequestState),
		metrics: &CoordinationMetrics{
			RequestsByType:    make(map[RequestType]int64),
			ResponsesByStatus: make(map[int]int64),
			RequestRates:      &RequestRates{},
			CurrentLoad:       &LoadMetrics{},
			Timestamp:         time.Now(),
		},
		config:    config,
		startTime: time.Now(),
	}

	// Start background cleanup and metrics collection
	go coordinator.backgroundCleanup()
	go coordinator.backgroundMetricsCollection()

	return coordinator
}

// CoordinateRequest coordinates a request, potentially deduplicating with ongoing requests
func (c *DefaultRequestCoordinator) CoordinateRequest(ctx context.Context, request *CoordinatedRequest) (*CoordinationResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Generate coordination key for deduplication
	coordKey := c.generateCoordinationKey(request)

	// Check if we can deduplicate with an existing request
	if c.config.DeduplicationEnabled {
		if existing, exists := c.activeRequests[coordKey]; exists {
			// Add this client to the waiting list
			existing.waitingClients = append(existing.waitingClients, ctx)

			// Update metrics
			c.metrics.DeduplicatedRequests++

			// Return in-progress result
			return &CoordinationResult{
				Type:                  CoordinationResultTypeInProgress,
				RequestID:             request.ID,
				Deduplicated:          true,
				CoordinatingRequestID: coordKey,
				StatusCode:            202, // Accepted
				ProcessingTime:        time.Since(existing.startTime),
			}, nil
		}
	}

	// Create new coordinated request state
	requestCtx, cancelFunc := context.WithTimeout(ctx, request.Timeout)
	state := &coordinatedRequestState{
		request:        request,
		status:         RequestStatusPending,
		resultChan:     make(chan *CoordinationResult, 1),
		errorChan:      make(chan error, 1),
		waitingClients: []context.Context{ctx},
		cancelFunc:     cancelFunc,
		startTime:      time.Now(),
		metrics: &RequestMetrics{
			RequestID: request.ID,
		},
	}

	// Add to active requests
	c.activeRequests[coordKey] = state

	// Update metrics
	c.metrics.TotalRequests++
	c.metrics.RequestsByType[request.RequestType]++

	// Start processing in background
	go c.processRequest(requestCtx, state)

	return &CoordinationResult{
		Type:           CoordinationResultTypeInProgress,
		RequestID:      request.ID,
		Deduplicated:   false,
		StatusCode:     202, // Accepted
		ProcessingTime: 0,
	}, nil
}

// GetActiveRequests returns currently active coordinated requests
func (c *DefaultRequestCoordinator) GetActiveRequests(ctx context.Context) ([]*ActiveRequest, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	activeRequests := make([]*ActiveRequest, 0, len(c.activeRequests))
	for _, state := range c.activeRequests {
		activeRequest := &ActiveRequest{
			Request:        state.request,
			Status:         state.status,
			WaitingClients: len(state.waitingClients),
			StartTime:      state.startTime,
			Progress:       state.progress,
		}
		activeRequests = append(activeRequests, activeRequest)
	}

	return activeRequests, nil
}

// CancelRequest cancels a coordinated request
func (c *DefaultRequestCoordinator) CancelRequest(ctx context.Context, requestID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Find the request by ID
	var state *coordinatedRequestState
	var key string
	for k, s := range c.activeRequests {
		if s.request.ID == requestID {
			state = s
			key = k
			break
		}
	}

	if state == nil {
		return fmt.Errorf("request not found: %s", requestID)
	}

	// Cancel the request
	state.cancelFunc()
	state.status = RequestStatusCancelled

	// Clean up
	delete(c.activeRequests, key)

	return nil
}

// HealthCheck returns the health status of the coordinator
func (c *DefaultRequestCoordinator) HealthCheck(ctx context.Context) (*CoordinatorHealth, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	totalWaitingClients := 0
	for _, state := range c.activeRequests {
		totalWaitingClients += len(state.waitingClients)
	}

	return &CoordinatorHealth{
		Healthy:        true,
		Status:         "operational",
		ActiveRequests: len(c.activeRequests),
		WaitingClients: totalWaitingClients,
		Uptime:         time.Since(c.startTime),
		LastCheck:      time.Now(),
	}, nil
}

// GetMetrics returns coordination metrics
func (c *DefaultRequestCoordinator) GetMetrics(ctx context.Context) (*CoordinationMetrics, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Update current load metrics
	c.metrics.CurrentLoad.ActiveRequests = len(c.activeRequests)

	// Calculate deduplication rate
	if c.metrics.TotalRequests > 0 {
		c.metrics.DeduplicationRate = float64(c.metrics.DeduplicatedRequests) / float64(c.metrics.TotalRequests)
	}

	// Update timestamp
	c.metrics.Timestamp = time.Now()

	return c.metrics, nil
}

// generateCoordinationKey generates a key for request deduplication
func (c *DefaultRequestCoordinator) generateCoordinationKey(request *CoordinatedRequest) string {
	return fmt.Sprintf("%s:%s:%s",
		request.RequestType,
		request.ImageRequest.NormalizedName,
		request.ImageRequest.Tag)
}

// processRequest processes a coordinated request
func (c *DefaultRequestCoordinator) processRequest(ctx context.Context, state *coordinatedRequestState) {
	state.status = RequestStatusProcessing

	// Simulate processing (in real implementation, this would call appropriate services)
	// For now, just simulate some work
	select {
	case <-time.After(100 * time.Millisecond):
		// Process completed successfully
		state.status = RequestStatusCompleted

		result := &CoordinationResult{
			Type:           CoordinationResultTypeCompleted,
			RequestID:      state.request.ID,
			StatusCode:     200,
			ProcessingTime: time.Since(state.startTime),
			Cacheable:      true,
			CacheTTL:       1 * time.Hour,
		}

		state.resultChan <- result

	case <-ctx.Done():
		// Request was cancelled or timed out
		state.status = RequestStatusCancelled
		state.errorChan <- ctx.Err()
	}

	// Clean up after processing
	c.cleanupRequest(state)
}

// cleanupRequest cleans up a completed request
func (c *DefaultRequestCoordinator) cleanupRequest(state *coordinatedRequestState) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Remove from active requests
	coordKey := c.generateCoordinationKey(state.request)
	delete(c.activeRequests, coordKey)
}

// backgroundCleanup performs periodic cleanup of stale requests
func (c *DefaultRequestCoordinator) backgroundCleanup() {
	ticker := time.NewTicker(c.config.CleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		c.performCleanup()
	}
}

// performCleanup removes stale or completed requests
func (c *DefaultRequestCoordinator) performCleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, state := range c.activeRequests {
		// Remove requests that have been running too long
		if now.Sub(state.startTime) > c.config.MaxTimeout {
			state.cancelFunc()
			delete(c.activeRequests, key)
		}

		// Remove completed requests
		if state.status == RequestStatusCompleted || state.status == RequestStatusFailed {
			delete(c.activeRequests, key)
		}
	}
}

// backgroundMetricsCollection performs periodic metrics collection
func (c *DefaultRequestCoordinator) backgroundMetricsCollection() {
	ticker := time.NewTicker(c.config.MetricsInterval)
	defer ticker.Stop()

	for range ticker.C {
		c.updateMetrics()
	}
}

// updateMetrics updates coordination metrics
func (c *DefaultRequestCoordinator) updateMetrics() {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Update current load
	c.metrics.CurrentLoad.ActiveRequests = len(c.activeRequests)

	// Calculate request rates (simplified)
	c.metrics.RequestRates.Current = float64(c.metrics.TotalRequests) / time.Since(c.startTime).Seconds()
}

// Error implements the error interface for CoordinationError
func (e *CoordinationError) Error() string {
	return fmt.Sprintf("coordination error: %s: %s", e.Code, e.Message)
}

// String returns a string representation of the coordinated request
func (r *CoordinatedRequest) String() string {
	return fmt.Sprintf("CoordinatedRequest[%s] %s %s:%s",
		r.ID,
		r.RequestType,
		r.ImageRequest.NormalizedName,
		r.ImageRequest.Tag)
}