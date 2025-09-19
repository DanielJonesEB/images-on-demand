package models

import (
	"fmt"
	"time"
)

// Config represents the application configuration
type Config struct {
	// Server configuration
	Server *ServerConfig `json:"server" yaml:"server"`

	// Registry configuration
	Registry *RegistryConfig `json:"registry" yaml:"registry"`

	// Build service configuration
	Build *BuildConfig `json:"build" yaml:"build"`

	// Backing registries configuration
	BackingRegistries []*BackingRegistryConfig `json:"backing_registries" yaml:"backing_registries"`

	// Cache configuration
	Cache *CacheConfig `json:"cache" yaml:"cache"`

	// Logging configuration
	Logging *LoggingConfig `json:"logging" yaml:"logging"`

	// Monitoring configuration
	Monitoring *MonitoringConfig `json:"monitoring" yaml:"monitoring"`

	// Security configuration
	Security *SecurityConfig `json:"security" yaml:"security"`
}

// ServerConfig contains HTTP server configuration
type ServerConfig struct {
	// Server listen address
	Address string `json:"address" yaml:"address"`

	// Server listen port
	Port int `json:"port" yaml:"port"`

	// Enable TLS
	TLSEnabled bool `json:"tls_enabled" yaml:"tls_enabled"`

	// TLS certificate file path
	TLSCertFile string `json:"tls_cert_file" yaml:"tls_cert_file"`

	// TLS private key file path
	TLSKeyFile string `json:"tls_key_file" yaml:"tls_key_file"`

	// Read timeout
	ReadTimeout time.Duration `json:"read_timeout" yaml:"read_timeout"`

	// Write timeout
	WriteTimeout time.Duration `json:"write_timeout" yaml:"write_timeout"`

	// Idle timeout
	IdleTimeout time.Duration `json:"idle_timeout" yaml:"idle_timeout"`

	// Maximum request size
	MaxRequestSize int64 `json:"max_request_size" yaml:"max_request_size"`

	// Enable request logging
	RequestLogging bool `json:"request_logging" yaml:"request_logging"`

	// CORS configuration
	CORS *CORSConfig `json:"cors" yaml:"cors"`
}

// CORSConfig contains CORS configuration
type CORSConfig struct {
	// Allowed origins
	AllowedOrigins []string `json:"allowed_origins" yaml:"allowed_origins"`

	// Allowed methods
	AllowedMethods []string `json:"allowed_methods" yaml:"allowed_methods"`

	// Allowed headers
	AllowedHeaders []string `json:"allowed_headers" yaml:"allowed_headers"`

	// Enable credentials
	AllowCredentials bool `json:"allow_credentials" yaml:"allow_credentials"`

	// Max age for preflight requests
	MaxAge time.Duration `json:"max_age" yaml:"max_age"`
}

// RegistryConfig contains OCI registry configuration
type RegistryConfig struct {
	// Registry name
	Name string `json:"name" yaml:"name"`

	// Registry hostname
	Hostname string `json:"hostname" yaml:"hostname"`

	// Public URL for registry
	PublicURL string `json:"public_url" yaml:"public_url"`

	// Enable v2 API
	V2Enabled bool `json:"v2_enabled" yaml:"v2_enabled"`

	// Enable manifest validation
	ManifestValidation bool `json:"manifest_validation" yaml:"manifest_validation"`

	// Maximum manifest size
	MaxManifestSize int64 `json:"max_manifest_size" yaml:"max_manifest_size"`

	// Default tag when none specified
	DefaultTag string `json:"default_tag" yaml:"default_tag"`

	// Supported architectures
	SupportedArchitectures []string `json:"supported_architectures" yaml:"supported_architectures"`

	// Image retention policy
	RetentionPolicy *RetentionPolicy `json:"retention_policy" yaml:"retention_policy"`
}

// RetentionPolicy defines image retention rules
type RetentionPolicy struct {
	// Enable retention policy
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Maximum age for images
	MaxAge time.Duration `json:"max_age" yaml:"max_age"`

	// Maximum number of images per repository
	MaxImages int `json:"max_images" yaml:"max_images"`

	// Keep images with these tags
	KeepTags []string `json:"keep_tags" yaml:"keep_tags"`

	// Cleanup interval
	CleanupInterval time.Duration `json:"cleanup_interval" yaml:"cleanup_interval"`
}

// BuildConfig contains build service configuration
type BuildConfig struct {
	// Enable build service
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Build method (docker, buildkit, etc.)
	Method string `json:"method" yaml:"method"`

	// Docker daemon socket
	DockerSocket string `json:"docker_socket" yaml:"docker_socket"`

	// Build timeout
	Timeout time.Duration `json:"timeout" yaml:"timeout"`

	// Maximum concurrent builds
	MaxConcurrentBuilds int `json:"max_concurrent_builds" yaml:"max_concurrent_builds"`

	// Build retry configuration
	RetryConfig *RetryConfig `json:"retry_config" yaml:"retry_config"`

	// Build resource limits
	ResourceLimits *ResourceLimits `json:"resource_limits" yaml:"resource_limits"`

	// Cache configuration for builds
	CacheConfig *BuildCacheConfig `json:"cache_config" yaml:"cache_config"`

	// Supported distributions
	SupportedDistributions []string `json:"supported_distributions" yaml:"supported_distributions"`

	// Package manager configurations
	PackageManagers map[string]*PackageManagerConfig `json:"package_managers" yaml:"package_managers"`
}

// RetryConfig contains retry configuration
type RetryConfig struct {
	// Maximum number of retries
	MaxRetries int `json:"max_retries" yaml:"max_retries"`

	// Initial retry delay
	InitialDelay time.Duration `json:"initial_delay" yaml:"initial_delay"`

	// Maximum retry delay
	MaxDelay time.Duration `json:"max_delay" yaml:"max_delay"`

	// Backoff multiplier
	BackoffMultiplier float64 `json:"backoff_multiplier" yaml:"backoff_multiplier"`

	// Jitter factor (0.0 to 1.0)
	JitterFactor float64 `json:"jitter_factor" yaml:"jitter_factor"`
}

// ResourceLimits contains resource limit configuration
type ResourceLimits struct {
	// CPU limit (cores)
	CPULimit float64 `json:"cpu_limit" yaml:"cpu_limit"`

	// Memory limit (bytes)
	MemoryLimit int64 `json:"memory_limit" yaml:"memory_limit"`

	// Disk space limit (bytes)
	DiskLimit int64 `json:"disk_limit" yaml:"disk_limit"`

	// Network bandwidth limit (bytes/sec)
	NetworkLimit int64 `json:"network_limit" yaml:"network_limit"`

	// Build time limit
	TimeLimit time.Duration `json:"time_limit" yaml:"time_limit"`
}

// BuildCacheConfig contains build cache configuration
type BuildCacheConfig struct {
	// Enable build cache
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Cache type (local, registry, etc.)
	Type string `json:"type" yaml:"type"`

	// Cache location/URL
	Location string `json:"location" yaml:"location"`

	// Cache size limit
	SizeLimit int64 `json:"size_limit" yaml:"size_limit"`

	// Cache TTL
	TTL time.Duration `json:"ttl" yaml:"ttl"`

	// Cache compression
	Compression bool `json:"compression" yaml:"compression"`
}

// PackageManagerConfig contains package manager configuration
type PackageManagerConfig struct {
	// Package manager name
	Name string `json:"name" yaml:"name"`

	// Package manager executable
	Executable string `json:"executable" yaml:"executable"`

	// Install command template
	InstallCommand string `json:"install_command" yaml:"install_command"`

	// Update command template
	UpdateCommand string `json:"update_command" yaml:"update_command"`

	// Search command template
	SearchCommand string `json:"search_command" yaml:"search_command"`

	// Repositories
	Repositories []string `json:"repositories" yaml:"repositories"`

	// Environment variables
	Environment map[string]string `json:"environment" yaml:"environment"`

	// Timeout for package operations
	Timeout time.Duration `json:"timeout" yaml:"timeout"`
}

// BackingRegistryConfig contains backing registry configuration
type BackingRegistryConfig struct {
	// Registry name/identifier
	Name string `json:"name" yaml:"name"`

	// Registry type (docker, ghcr, ecr, etc.)
	Type string `json:"type" yaml:"type"`

	// Registry URL
	URL string `json:"url" yaml:"url"`

	// Authentication configuration
	Auth *AuthConfig `json:"auth" yaml:"auth"`

	// Enable this registry
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Registry priority (higher = higher priority)
	Priority int `json:"priority" yaml:"priority"`

	// Request timeout
	Timeout time.Duration `json:"timeout" yaml:"timeout"`

	// Retry configuration
	RetryConfig *RetryConfig `json:"retry_config" yaml:"retry_config"`

	// Rate limiting
	RateLimit *RateLimitConfig `json:"rate_limit" yaml:"rate_limit"`

	// TLS configuration
	TLS *TLSConfig `json:"tls" yaml:"tls"`
}

// AuthConfig contains authentication configuration
type AuthConfig struct {
	// Authentication type (basic, bearer, oauth2, etc.)
	Type string `json:"type" yaml:"type"`

	// Username for basic auth
	Username string `json:"username" yaml:"username"`

	// Password for basic auth
	Password string `json:"password" yaml:"password"`

	// Token for bearer auth
	Token string `json:"token" yaml:"token"`

	// OAuth2 configuration
	OAuth2 *OAuth2Config `json:"oauth2" yaml:"oauth2"`

	// AWS configuration for ECR
	AWS *AWSConfig `json:"aws" yaml:"aws"`
}

// OAuth2Config contains OAuth2 configuration
type OAuth2Config struct {
	// Client ID
	ClientID string `json:"client_id" yaml:"client_id"`

	// Client secret
	ClientSecret string `json:"client_secret" yaml:"client_secret"`

	// Token URL
	TokenURL string `json:"token_url" yaml:"token_url"`

	// Scopes
	Scopes []string `json:"scopes" yaml:"scopes"`
}

// AWSConfig contains AWS configuration
type AWSConfig struct {
	// AWS region
	Region string `json:"region" yaml:"region"`

	// AWS access key ID
	AccessKeyID string `json:"access_key_id" yaml:"access_key_id"`

	// AWS secret access key
	SecretAccessKey string `json:"secret_access_key" yaml:"secret_access_key"`

	// AWS session token
	SessionToken string `json:"session_token" yaml:"session_token"`

	// Use instance profile
	UseInstanceProfile bool `json:"use_instance_profile" yaml:"use_instance_profile"`
}

// RateLimitConfig contains rate limiting configuration
type RateLimitConfig struct {
	// Enable rate limiting
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Requests per second
	RequestsPerSecond float64 `json:"requests_per_second" yaml:"requests_per_second"`

	// Burst size
	BurstSize int `json:"burst_size" yaml:"burst_size"`
}

// TLSConfig contains TLS configuration
type TLSConfig struct {
	// Enable TLS
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Skip certificate verification
	InsecureSkipVerify bool `json:"insecure_skip_verify" yaml:"insecure_skip_verify"`

	// CA certificate file
	CAFile string `json:"ca_file" yaml:"ca_file"`

	// Client certificate file
	CertFile string `json:"cert_file" yaml:"cert_file"`

	// Client key file
	KeyFile string `json:"key_file" yaml:"key_file"`
}

// CacheConfig contains cache configuration
type CacheConfig struct {
	// Cache type (memory, redis, etc.)
	Type string `json:"type" yaml:"type"`

	// Redis configuration
	Redis *RedisConfig `json:"redis" yaml:"redis"`

	// Memory cache configuration
	Memory *MemoryCacheConfig `json:"memory" yaml:"memory"`

	// Default TTL for cache entries
	DefaultTTL time.Duration `json:"default_ttl" yaml:"default_ttl"`

	// Maximum cache size
	MaxSize int64 `json:"max_size" yaml:"max_size"`
}

// RedisConfig contains Redis cache configuration
type RedisConfig struct {
	// Redis address
	Address string `json:"address" yaml:"address"`

	// Redis password
	Password string `json:"password" yaml:"password"`

	// Redis database number
	Database int `json:"database" yaml:"database"`

	// Connection timeout
	ConnectTimeout time.Duration `json:"connect_timeout" yaml:"connect_timeout"`

	// Read timeout
	ReadTimeout time.Duration `json:"read_timeout" yaml:"read_timeout"`

	// Write timeout
	WriteTimeout time.Duration `json:"write_timeout" yaml:"write_timeout"`

	// Pool size
	PoolSize int `json:"pool_size" yaml:"pool_size"`
}

// MemoryCacheConfig contains memory cache configuration
type MemoryCacheConfig struct {
	// Maximum number of entries
	MaxEntries int `json:"max_entries" yaml:"max_entries"`

	// Cleanup interval
	CleanupInterval time.Duration `json:"cleanup_interval" yaml:"cleanup_interval"`
}

// LoggingConfig contains logging configuration
type LoggingConfig struct {
	// Log level (debug, info, warn, error)
	Level string `json:"level" yaml:"level"`

	// Log format (json, text)
	Format string `json:"format" yaml:"format"`

	// Log output (stdout, stderr, file)
	Output string `json:"output" yaml:"output"`

	// Log file path (if output is file)
	FilePath string `json:"file_path" yaml:"file_path"`

	// Maximum log file size
	MaxFileSize int64 `json:"max_file_size" yaml:"max_file_size"`

	// Maximum number of log files
	MaxFiles int `json:"max_files" yaml:"max_files"`

	// Enable log rotation
	Rotation bool `json:"rotation" yaml:"rotation"`

	// Enable structured logging
	Structured bool `json:"structured" yaml:"structured"`
}

// MonitoringConfig contains monitoring configuration
type MonitoringConfig struct {
	// Enable monitoring
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Metrics configuration
	Metrics *MetricsConfig `json:"metrics" yaml:"metrics"`

	// Health check configuration
	HealthCheck *HealthCheckConfig `json:"health_check" yaml:"health_check"`

	// Tracing configuration
	Tracing *TracingConfig `json:"tracing" yaml:"tracing"`
}

// MetricsConfig contains metrics configuration
type MetricsConfig struct {
	// Enable metrics
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Metrics endpoint path
	Path string `json:"path" yaml:"path"`

	// Metrics port (if different from main server)
	Port int `json:"port" yaml:"port"`

	// Metrics format (prometheus, json)
	Format string `json:"format" yaml:"format"`
}

// HealthCheckConfig contains health check configuration
type HealthCheckConfig struct {
	// Health check endpoint path
	Path string `json:"path" yaml:"path"`

	// Include backing registry status
	IncludeBackingRegistries bool `json:"include_backing_registries" yaml:"include_backing_registries"`

	// Include build service status
	IncludeBuildService bool `json:"include_build_service" yaml:"include_build_service"`

	// Health check timeout
	Timeout time.Duration `json:"timeout" yaml:"timeout"`
}

// TracingConfig contains tracing configuration
type TracingConfig struct {
	// Enable tracing
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Tracing backend (jaeger, zipkin, etc.)
	Backend string `json:"backend" yaml:"backend"`

	// Tracing endpoint
	Endpoint string `json:"endpoint" yaml:"endpoint"`

	// Sample rate (0.0 to 1.0)
	SampleRate float64 `json:"sample_rate" yaml:"sample_rate"`
}

// SecurityConfig contains security configuration
type SecurityConfig struct {
	// Enable authentication
	AuthEnabled bool `json:"auth_enabled" yaml:"auth_enabled"`

	// Authentication configuration
	Auth *AuthConfig `json:"auth" yaml:"auth"`

	// Enable authorization
	AuthzEnabled bool `json:"authz_enabled" yaml:"authz_enabled"`

	// JWT configuration
	JWT *JWTConfig `json:"jwt" yaml:"jwt"`

	// Rate limiting configuration
	RateLimit *RateLimitConfig `json:"rate_limit" yaml:"rate_limit"`

	// HTTPS redirect
	HTTPSRedirect bool `json:"https_redirect" yaml:"https_redirect"`

	// Security headers
	SecurityHeaders *SecurityHeaders `json:"security_headers" yaml:"security_headers"`
}

// JWTConfig contains JWT configuration
type JWTConfig struct {
	// JWT secret key
	SecretKey string `json:"secret_key" yaml:"secret_key"`

	// JWT issuer
	Issuer string `json:"issuer" yaml:"issuer"`

	// JWT audience
	Audience string `json:"audience" yaml:"audience"`

	// JWT expiration time
	ExpirationTime time.Duration `json:"expiration_time" yaml:"expiration_time"`
}

// SecurityHeaders contains security headers configuration
type SecurityHeaders struct {
	// Enable security headers
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Content Security Policy
	ContentSecurityPolicy string `json:"content_security_policy" yaml:"content_security_policy"`

	// X-Frame-Options
	XFrameOptions string `json:"x_frame_options" yaml:"x_frame_options"`

	// X-Content-Type-Options
	XContentTypeOptions string `json:"x_content_type_options" yaml:"x_content_type_options"`

	// Strict-Transport-Security
	StrictTransportSecurity string `json:"strict_transport_security" yaml:"strict_transport_security"`
}

// NewDefaultConfig returns a default configuration
func NewDefaultConfig() *Config {
	return &Config{
		Server: &ServerConfig{
			Address:        "0.0.0.0",
			Port:           8080,
			TLSEnabled:     false,
			ReadTimeout:    30 * time.Second,
			WriteTimeout:   30 * time.Second,
			IdleTimeout:    60 * time.Second,
			MaxRequestSize: 100 * 1024 * 1024, // 100MB
			RequestLogging: true,
		},
		Registry: &RegistryConfig{
			Name:                   "on-demand-registry",
			Hostname:               "localhost",
			PublicURL:              "http://localhost:8080",
			V2Enabled:              true,
			ManifestValidation:     true,
			MaxManifestSize:        1024 * 1024, // 1MB
			DefaultTag:             "latest",
			SupportedArchitectures: []string{"amd64", "arm64"},
		},
		Build: &BuildConfig{
			Enabled:             true,
			Method:              "docker",
			DockerSocket:        "/var/run/docker.sock",
			Timeout:             30 * time.Minute,
			MaxConcurrentBuilds: 5,
			SupportedDistributions: []string{"alpine", "ubuntu"},
			RetryConfig: &RetryConfig{
				MaxRetries:        3,
				InitialDelay:      5 * time.Second,
				MaxDelay:          5 * time.Minute,
				BackoffMultiplier: 2.0,
				JitterFactor:      0.1,
			},
		},
		Cache: &CacheConfig{
			Type:       "memory",
			DefaultTTL: 24 * time.Hour,
			MaxSize:    1024 * 1024 * 1024, // 1GB
			Memory: &MemoryCacheConfig{
				MaxEntries:      10000,
				CleanupInterval: 10 * time.Minute,
			},
		},
		Logging: &LoggingConfig{
			Level:      "info",
			Format:     "json",
			Output:     "stdout",
			Structured: true,
		},
		Monitoring: &MonitoringConfig{
			Enabled: true,
			Metrics: &MetricsConfig{
				Enabled: true,
				Path:    "/metrics",
				Format:  "prometheus",
			},
			HealthCheck: &HealthCheckConfig{
				Path:                     "/health",
				IncludeBackingRegistries: true,
				IncludeBuildService:      true,
				Timeout:                  5 * time.Second,
			},
		},
		Security: &SecurityConfig{
			AuthEnabled:  false,
			AuthzEnabled: false,
			RateLimit: &RateLimitConfig{
				Enabled:           true,
				RequestsPerSecond: 100.0,
				BurstSize:         200,
			},
		},
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	var errors []string

	// Validate server config
	if c.Server != nil {
		if c.Server.Port <= 0 || c.Server.Port > 65535 {
			errors = append(errors, fmt.Sprintf("invalid server port: %d", c.Server.Port))
		}
	}

	// Validate registry config
	if c.Registry != nil {
		if c.Registry.Name == "" {
			errors = append(errors, "registry name cannot be empty")
		}
	}

	// Validate build config
	if c.Build != nil && c.Build.Enabled {
		if c.Build.MaxConcurrentBuilds <= 0 {
			errors = append(errors, "max concurrent builds must be greater than 0")
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("configuration validation failed: %v", errors)
	}

	return nil
}