package contract_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"on-demand-container-registry/src/lib"
	"on-demand-container-registry/src/services"
)

// createTagsTestServer creates a test server with real implementations for contract testing
func createTagsTestServer() *httptest.Server {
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
	mockRegistry := services.NewMockBackingRegistry()
	mockBuilder := services.NewMockBuildService()
	normalizer := services.NewImageNormalizer()
	coordinator := services.NewRequestCoordinator()

	// Set up test data in the mock registry
	mockRegistry.AddMockImage(
		"alpine-curl-git",
		"latest",
		"sha256:abc123def456789",
		[]byte(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.manifest.v1+json"}`),
		1024*1024,
	)

	registryService := services.NewRegistryService(&services.RegistryServiceConfig{
		BackingRegistry:    mockRegistry,
		BuildService:       mockBuilder,
		ImageNormalizer:    normalizer,
		RequestCoordinator: coordinator,
		Logger:             logger,
	})

	// Create server
	serverLib := lib.NewServer(config, logger, registryService)
	return httptest.NewServer(serverLib.GetHandler())
}

var _ = Describe("Tags List API Contract", func() {
	var (
		server *httptest.Server
		client *http.Client
	)

	BeforeEach(func() {
		server = createTagsTestServer()
		client = &http.Client{}
	})

	AfterEach(func() {
		server.Close()
	})

	Describe("GET /v2/{name}/tags/list", func() {
		Context("when image exists", func() {
			It("should return 200 OK with tags list", func() {
				req, err := http.NewRequest("GET", server.URL+"/v2/alpine-curl-git/tags/list", nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Contract test: must return 200 status
				Expect(resp.StatusCode).To(Equal(http.StatusOK))

				// Contract test: must include Content-Type header
				contentType := resp.Header.Get("Content-Type")
				Expect(contentType).To(ContainSubstring("application/json"))

				// Contract test: response body must be valid JSON with required fields
				body, err := io.ReadAll(resp.Body)
				Expect(err).ToNot(HaveOccurred())

				var tagsList map[string]interface{}
				err = json.Unmarshal(body, &tagsList)
				Expect(err).ToNot(HaveOccurred())

				// Contract test: must have required fields per OCI spec
				Expect(tagsList).To(HaveKey("name"))
				Expect(tagsList).To(HaveKey("tags"))

				// Contract test: name should match the requested image
				Expect(tagsList["name"]).To(Equal("alpine-curl-git"))

				// Contract test: tags should be an array
				tags, ok := tagsList["tags"].([]interface{})
				Expect(ok).To(BeTrue())
				Expect(len(tags)).To(BeNumerically(">=", 0))
			})

			It("should include latest tag when available", func() {
				req, err := http.NewRequest("GET", server.URL+"/v2/alpine-curl-git/tags/list", nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				if resp.StatusCode == http.StatusOK {
					body, err := io.ReadAll(resp.Body)
					Expect(err).ToNot(HaveOccurred())

					var tagsList map[string]interface{}
					err = json.Unmarshal(body, &tagsList)
					Expect(err).ToNot(HaveOccurred())

					tags, ok := tagsList["tags"].([]interface{})
					Expect(ok).To(BeTrue())

					// Contract test: should contain at least "latest" tag if image exists
					if len(tags) > 0 {
						hasLatest := false
						for _, tag := range tags {
							if tag == "latest" {
								hasLatest = true
								break
							}
						}
						Expect(hasLatest).To(BeTrue())
					}
				}
			})
		})

		Context("when image does not exist", func() {
			It("should return 404 Not Found with error details", func() {
				req, err := http.NewRequest("GET", server.URL+"/v2/nonexistent-image/tags/list", nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Contract test: must return 404 for non-existent images
				Expect(resp.StatusCode).To(Equal(http.StatusNotFound))

				// Contract test: error response should be JSON
				contentType := resp.Header.Get("Content-Type")
				Expect(contentType).To(ContainSubstring("application/json"))

				// Contract test: error response should have required fields
				body, err := io.ReadAll(resp.Body)
				Expect(err).ToNot(HaveOccurred())

				var errorResp map[string]interface{}
				err = json.Unmarshal(body, &errorResp)
				Expect(err).ToNot(HaveOccurred())

				Expect(errorResp).To(HaveKey("errors"))
				errors, ok := errorResp["errors"].([]interface{})
				Expect(ok).To(BeTrue())
				Expect(len(errors)).To(BeNumerically(">", 0))
				firstError, ok := errors[0].(map[string]interface{})
				Expect(ok).To(BeTrue())
				Expect(firstError).To(HaveKey("code"))
				Expect(firstError["code"]).To(Equal("NAME_UNKNOWN"))
				Expect(firstError).To(HaveKey("message"))
			})
		})

		Context("when using pagination", func() {
			It("should support n parameter for limiting results", func() {
				req, err := http.NewRequest("GET", server.URL+"/v2/alpine-curl-git/tags/list?n=10", nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				if resp.StatusCode == http.StatusOK {
					body, err := io.ReadAll(resp.Body)
					Expect(err).ToNot(HaveOccurred())

					var tagsList map[string]interface{}
					err = json.Unmarshal(body, &tagsList)
					Expect(err).ToNot(HaveOccurred())

					tags, ok := tagsList["tags"].([]interface{})
					Expect(ok).To(BeTrue())

					// Contract test: should respect n parameter
					Expect(len(tags)).To(BeNumerically("<=", 10))
				}
			})

			It("should support last parameter for pagination", func() {
				req, err := http.NewRequest("GET", server.URL+"/v2/alpine-curl-git/tags/list?last=v1.0", nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Contract test: should accept last parameter without error
				Expect(resp.StatusCode).To(BeElementOf([]int{http.StatusOK, http.StatusNotFound}))
			})
		})

		Context("when using invalid image names", func() {
			It("should return 404 for invalid image name format", func() {
				req, err := http.NewRequest("GET", server.URL+"/v2/INVALID-NAME/tags/list", nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Contract test: must return 404 for invalid image names
				Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
			})
		})

		Context("when using unsupported methods", func() {
			It("should return 405 Method Not Allowed for POST", func() {
				req, err := http.NewRequest("POST", server.URL+"/v2/alpine-curl-git/tags/list", nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Contract test: should reject write methods
				Expect(resp.StatusCode).To(Equal(http.StatusMethodNotAllowed))
			})

			It("should return 405 Method Not Allowed for PUT", func() {
				req, err := http.NewRequest("PUT", server.URL+"/v2/alpine-curl-git/tags/list", nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Contract test: should reject write methods
				Expect(resp.StatusCode).To(Equal(http.StatusMethodNotAllowed))
			})
		})
	})
})