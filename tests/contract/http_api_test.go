package contract_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"on-demand-container-registry/src/lib"
	"on-demand-container-registry/src/services"
)

var _ = Describe("HTTP API Contract Tests", func() {
	var (
		server          *httptest.Server
		client          *http.Client
		mockRegistry    *services.MockBackingRegistry
		registryService *services.RegistryService
	)

	BeforeEach(func() {
		// Create a minimal logger for testing
		logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))

		// Create test configuration
		config := &lib.Config{
			Server: lib.ServerConfig{
				Host:         "localhost",
				Port:         8080,
				ReadTimeout:  30,
				WriteTimeout: 30,
				IdleTimeout:  120,
			},
			Registry: lib.RegistryConfig{
				Type:      "mock",
				URL:       "",
				Namespace: "test",
			},
			Build: lib.BuildConfig{
				ServiceType: "mock",
				Timeout:     60,
				Retries:     1,
			},
			Logging: lib.LoggingConfig{
				Level:  "error",
				Format: "text",
			},
		}

		// Create services
		mockRegistry = services.NewMockBackingRegistry()
		mockBuilder := services.NewMockBuildService()
		normalizer := services.NewImageNormalizer()
		coordinator := services.NewRequestCoordinator()

		registryService = services.NewRegistryService(&services.RegistryServiceConfig{
			BackingRegistry:    mockRegistry,
			BuildService:       mockBuilder,
			ImageNormalizer:    normalizer,
			RequestCoordinator: coordinator,
			Logger:             logger,
		})

		// Set up test data in the mock registry
		mockRegistry.AddMockImage(
			"alpine-curl-git",
			"latest",
			"sha256:abc123def456789",
			[]byte(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.manifest.v1+json"}`),
			1024*1024,
		)

		// Create server
		serverLib := lib.NewServer(config, logger, registryService)
		server = httptest.NewServer(serverLib.GetHandler())
		client = &http.Client{}
	})

	AfterEach(func() {
		server.Close()
	})

	Describe("GET /v2/", func() {
		It("should return 200 OK with Docker-Distribution-API-Version header", func() {
			req, err := http.NewRequest("GET", server.URL+"/v2/", nil)
			Expect(err).ToNot(HaveOccurred())

			resp, err := client.Do(req)
			Expect(err).ToNot(HaveOccurred())
			defer resp.Body.Close()

			// Contract test: must return 200 status
			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			// Contract test: must include Docker-Distribution-API-Version header
			apiVersion := resp.Header.Get("Docker-Distribution-API-Version")
			Expect(apiVersion).To(Equal("registry/2.0"))
		})

		It("should accept HEAD requests on the same endpoint", func() {
			req, err := http.NewRequest("HEAD", server.URL+"/v2/", nil)
			Expect(err).ToNot(HaveOccurred())

			resp, err := client.Do(req)
			Expect(err).ToNot(HaveOccurred())
			defer resp.Body.Close()

			// Contract test: HEAD should also return 200
			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			// Contract test: must include Docker-Distribution-API-Version header
			apiVersion := resp.Header.Get("Docker-Distribution-API-Version")
			Expect(apiVersion).To(Equal("registry/2.0"))
		})
	})

	Describe("GET /v2/{name}/manifests/{reference}", func() {
		It("should return 200 OK for existing image", func() {
			req, err := http.NewRequest("GET", server.URL+"/v2/alpine-curl-git/manifests/latest", nil)
			Expect(err).ToNot(HaveOccurred())
			req.Header.Set("Accept", "application/vnd.oci.image.manifest.v1+json")

			resp, err := client.Do(req)
			Expect(err).ToNot(HaveOccurred())
			defer resp.Body.Close()

			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			Expect(resp.Header.Get("Content-Type")).To(ContainSubstring("application/vnd.oci.image.manifest.v1+json"))
		})

		It("should return 404 for non-existent image", func() {
			req, err := http.NewRequest("GET", server.URL+"/v2/nonexistent/manifests/latest", nil)
			Expect(err).ToNot(HaveOccurred())

			resp, err := client.Do(req)
			Expect(err).ToNot(HaveOccurred())
			defer resp.Body.Close()

			Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
			Expect(resp.Header.Get("Content-Type")).To(ContainSubstring("application/json"))
		})
	})

	Describe("GET /health", func() {
		It("should return 200 OK", func() {
			req, err := http.NewRequest("GET", server.URL+"/health", nil)
			Expect(err).ToNot(HaveOccurred())

			resp, err := client.Do(req)
			Expect(err).ToNot(HaveOccurred())
			defer resp.Body.Close()

			Expect(resp.StatusCode).To(Equal(http.StatusOK))
		})
	})
})