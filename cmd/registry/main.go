package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"on-demand-container-registry/src/lib"
	"on-demand-container-registry/src/services"
)

var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {
	// Parse CLI arguments
	var (
		port           = flag.Int("port", 0, "Server port (overrides SERVER_PORT env var)")
		backingRegistry = flag.String("backing-registry", "", "Backing registry type: mock, docker, ghcr (overrides REGISTRY_TYPE env var)")
		showHelp       = flag.Bool("help", false, "Show help message")
	)
	flag.Parse()

	if *showHelp {
		fmt.Printf("On-Demand Container Registry v%s (built %s, commit %s)\n\n", Version, BuildTime, GitCommit)
		fmt.Println("Usage:")
		flag.CommandLine.SetOutput(os.Stdout) // Ensure flag defaults go to stdout
		flag.PrintDefaults()
		os.Exit(0)
	}

	fmt.Printf("On-Demand Container Registry v%s (built %s, commit %s)\n", Version, BuildTime, GitCommit)

	config, err := lib.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Override config with CLI arguments
	if *port != 0 {
		config.Server.Port = *port
	}
	if *backingRegistry != "" {
		config.Registry.Type = *backingRegistry
	}

	// Re-validate config after CLI overrides
	if err := config.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Invalid configuration: %v\n", err)
		os.Exit(1)
	}

	logger := setupLogger(config)
	logger.Info("Starting registry service",
		"version", Version,
		"server_addr", config.GetServerAddr(),
		"registry_type", config.Registry.Type,
		"build_service", config.Build.ServiceType,
	)

	registryService, err := createRegistryService(config, logger)
	if err != nil {
		logger.Error("Failed to create registry service", "error", err)
		os.Exit(1)
	}

	server := lib.NewServer(config, logger, registryService)

	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		logger.Info("Received shutdown signal")
		cancel()

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()

		if err := server.Stop(shutdownCtx); err != nil {
			logger.Error("Error during server shutdown", "error", err)
		}
	}()

	logger.Info("Registry service ready", "addr", server.GetAddr())

	if err := server.Start(); err != nil {
		logger.Error("Server failed", "error", err)
		os.Exit(1)
	}
}

func setupLogger(config *lib.Config) *slog.Logger {
	var level slog.Level
	switch config.Logging.Level {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level: level,
	}

	var handler slog.Handler
	if config.Logging.Format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}

func createRegistryService(config *lib.Config, logger *slog.Logger) (*services.RegistryService, error) {
	backingRegistry, err := createBackingRegistry(config, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create backing registry: %w", err)
	}

	buildService, err := createBuildService(config, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create build service: %w", err)
	}

	normalizer := services.NewImageNormalizer()
	coordinator := services.NewRequestCoordinator()

	serviceConfig := &services.RegistryServiceConfig{
		BackingRegistry:    backingRegistry,
		BuildService:       buildService,
		ImageNormalizer:    normalizer,
		RequestCoordinator: coordinator,
		Logger:             logger,
	}

	return services.NewRegistryService(serviceConfig), nil
}

func createBackingRegistry(config *lib.Config, logger *slog.Logger) (services.BackingRegistry, error) {
	switch config.Registry.Type {
	case "mock":
		logger.Info("Using mock backing registry")
		return services.NewMockBackingRegistry(), nil
	case "docker":
		logger.Info("Using docker backing registry")
		return services.NewMockBackingRegistry(), nil // For now, use mock for all types
	case "ghcr":
		logger.Info("Using GHCR backing registry")
		return services.NewMockBackingRegistry(), nil // For now, use mock for all types
	default:
		return nil, fmt.Errorf("unsupported registry type: %s", config.Registry.Type)
	}
}

func createBuildService(config *lib.Config, logger *slog.Logger) (services.BuildService, error) {
	switch config.Build.ServiceType {
	case "mock":
		logger.Info("Using mock build service")
		return services.NewMockBuildService(), nil
	case "docker":
		logger.Info("Using docker build service")
		return services.NewDockerBuildService()
	default:
		return nil, fmt.Errorf("unsupported build service type: %s", config.Build.ServiceType)
	}
}