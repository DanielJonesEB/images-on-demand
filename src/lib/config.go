package lib

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Server  ServerConfig  `json:"server"`
	Registry RegistryConfig `json:"registry"`
	Build   BuildConfig   `json:"build"`
	Logging LoggingConfig `json:"logging"`
}

type ServerConfig struct {
	Host         string `json:"host"`
	Port         int    `json:"port"`
	ReadTimeout  int    `json:"readTimeout"`
	WriteTimeout int    `json:"writeTimeout"`
	IdleTimeout  int    `json:"idleTimeout"`
}

type RegistryConfig struct {
	Type      string `json:"type"`
	URL       string `json:"url"`
	Namespace string `json:"namespace"`
	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
}

type BuildConfig struct {
	ServiceType string `json:"serviceType"`
	Timeout     int    `json:"timeout"`
	Retries     int    `json:"retries"`
}

type LoggingConfig struct {
	Level  string `json:"level"`
	Format string `json:"format"`
}

func LoadConfig() (*Config, error) {
	config := &Config{
		Server: ServerConfig{
			Host:         getEnvWithDefault("SERVER_HOST", "0.0.0.0"),
			Port:         getEnvIntWithDefault("SERVER_PORT", 8080),
			ReadTimeout:  getEnvIntWithDefault("SERVER_READ_TIMEOUT", 30),
			WriteTimeout: getEnvIntWithDefault("SERVER_WRITE_TIMEOUT", 30),
			IdleTimeout:  getEnvIntWithDefault("SERVER_IDLE_TIMEOUT", 120),
		},
		Registry: RegistryConfig{
			Type:      getEnvWithDefault("REGISTRY_TYPE", "mock"),
			URL:       getEnvWithDefault("REGISTRY_URL", ""),
			Namespace: getEnvWithDefault("REGISTRY_NAMESPACE", "on-demand"),
			Username:  os.Getenv("REGISTRY_USERNAME"),
			Password:  os.Getenv("REGISTRY_PASSWORD"),
		},
		Build: BuildConfig{
			ServiceType: getEnvWithDefault("BUILD_SERVICE_TYPE", "mock"),
			Timeout:     getEnvIntWithDefault("BUILD_TIMEOUT", 300),
			Retries:     getEnvIntWithDefault("BUILD_RETRIES", 3),
		},
		Logging: LoggingConfig{
			Level:  getEnvWithDefault("LOG_LEVEL", "info"),
			Format: getEnvWithDefault("LOG_FORMAT", "text"),
		},
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("server port must be between 1 and 65535")
	}

	if c.Server.Host == "" {
		return fmt.Errorf("server host cannot be empty")
	}

	validRegistryTypes := map[string]bool{
		"mock":   true,
		"docker": true,
		"ghcr":   true,
	}
	if !validRegistryTypes[c.Registry.Type] {
		return fmt.Errorf("unsupported registry type: %s", c.Registry.Type)
	}

	// Set default URLs for registry types if not provided
	if c.Registry.Type != "mock" && c.Registry.URL == "" {
		switch c.Registry.Type {
		case "docker":
			c.Registry.URL = "https://registry-1.docker.io"
		case "ghcr":
			c.Registry.URL = "https://ghcr.io"
		default:
			return fmt.Errorf("registry URL is required for registry type: %s", c.Registry.Type)
		}
	}

	validBuildTypes := map[string]bool{
		"mock":   true,
		"docker": true,
	}
	if !validBuildTypes[c.Build.ServiceType] {
		return fmt.Errorf("unsupported build service type: %s", c.Build.ServiceType)
	}

	if c.Build.Timeout <= 0 {
		return fmt.Errorf("build timeout must be positive")
	}

	if c.Build.Retries < 0 {
		return fmt.Errorf("build retries cannot be negative")
	}

	validLogLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLogLevels[strings.ToLower(c.Logging.Level)] {
		return fmt.Errorf("unsupported log level: %s", c.Logging.Level)
	}

	validLogFormats := map[string]bool{
		"text": true,
		"json": true,
	}
	if !validLogFormats[strings.ToLower(c.Logging.Format)] {
		return fmt.Errorf("unsupported log format: %s", c.Logging.Format)
	}

	return nil
}

func (c *Config) GetServerAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvIntWithDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}