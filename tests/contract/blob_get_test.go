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

// CreateTestServer creates a test server with real implementations for contract testing
func CreateTestServer() *httptest.Server {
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

	// Add specific blob that tests expect (ensure proper 64-character hex digest)
	mockRegistry.AddMockBlob(
		"sha256:b49b96bfa4c6c7d5e6e7e8c1e9a7b9c8d7e6f5a4b3c2d1e0f9e8d7c6b5a49e89",
		[]byte("test blob content for contract testing"),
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

var _ = Describe("Blob GET API Contract", func() {
	var (
		server *httptest.Server
		client *http.Client
	)

	BeforeEach(func() {
		server = CreateTestServer()
		client = &http.Client{}
	})

	AfterEach(func() {
		server.Close()
	})

	Describe("GET /v2/{name}/blobs/{digest}", func() {
		Context("when blob exists", func() {
			It("should return 200 OK with blob content", func() {
				digest := "sha256:b49b96bfa4c6c7d5e6e7e8c1e9a7b9c8d7e6f5a4b3c2d1e0f9e8d7c6b5a49e89"
				req, err := http.NewRequest("GET", server.URL+"/v2/alpine-curl-git/blobs/"+digest, nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Debug: print response if not 200
				if resp.StatusCode != http.StatusOK {
					body, _ := io.ReadAll(resp.Body)
					GinkgoWriter.Printf("Response status: %d, body: %s\n", resp.StatusCode, string(body))
				}

				// Contract test: must return 200 status
				Expect(resp.StatusCode).To(Equal(http.StatusOK))

				// Contract test: must include Content-Type header
				contentType := resp.Header.Get("Content-Type")
				Expect(contentType).To(Equal("application/octet-stream"))

				// Contract test: must include Content-Length header
				contentLength := resp.Header.Get("Content-Length")
				Expect(contentLength).ToNot(BeEmpty())

				// Contract test: must include Docker-Content-Digest header
				responseDigest := resp.Header.Get("Docker-Content-Digest")
				Expect(responseDigest).To(Equal(digest))

				// Contract test: response body should contain blob data
				body, err := io.ReadAll(resp.Body)
				Expect(err).ToNot(HaveOccurred())
				Expect(len(body)).To(BeNumerically(">", 0))
			})

			It("should accept HEAD requests for blob existence checks", func() {
				digest := "sha256:b49b96bfa4c6c7d5e6e7e8c1e9a7b9c8d7e6f5a4b3c2d1e0f9e8d7c6b5a49e89"
				req, err := http.NewRequest("HEAD", server.URL+"/v2/alpine-curl-git/blobs/"+digest, nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Contract test: HEAD should return same status and headers as GET
				Expect(resp.StatusCode).To(Equal(http.StatusOK))
				Expect(resp.Header.Get("Content-Type")).To(Equal("application/octet-stream"))
				Expect(resp.Header.Get("Docker-Content-Digest")).To(Equal(digest))
			})
		})

		Context("when blob does not exist", func() {
			It("should return 404 Not Found with error details", func() {
				digest := "sha256:9999999999999999999999999999999999999999999999999999999999999999"
				req, err := http.NewRequest("GET", server.URL+"/v2/alpine-curl-git/blobs/"+digest, nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Debug: print response if not 404
				if resp.StatusCode != http.StatusNotFound {
					body, _ := io.ReadAll(resp.Body)
					GinkgoWriter.Printf("Non-existent blob response status: %d, body: %s\n", resp.StatusCode, string(body))
				}

				// Contract test: must return 404 for non-existent blobs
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
				Expect(firstError["code"]).To(Equal("BLOB_UNKNOWN"))
				Expect(firstError).To(HaveKey("message"))
			})
		})

		Context("when using invalid digest format", func() {
			It("should return 400 Bad Request for malformed digest", func() {
				invalidDigest := "invaliddigest"
				req, err := http.NewRequest("GET", server.URL+"/v2/alpine-curl-git/blobs/"+invalidDigest, nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Contract test: must return 400 for invalid digest format
				Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
			})

			It("should return 400 Bad Request for wrong digest algorithm", func() {
				invalidDigest := "md5:5d41402abc4b2a76b9719d911017c592"
				req, err := http.NewRequest("GET", server.URL+"/v2/alpine-curl-git/blobs/"+invalidDigest, nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Contract test: must return 400 for unsupported digest algorithm
				Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
			})
		})

		Context("when image name is invalid", func() {
			It("should return 404 for invalid image name", func() {
				digest := "sha256:b49b96bfa4c6c7d5e6e7e8c1e9a7b9c8d7e6f5a4b3c2d1e0f9e8d7c6b5a49e89"
				req, err := http.NewRequest("GET", server.URL+"/v2/INVALID-NAME/blobs/"+digest, nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Debug: print response if not 404
				if resp.StatusCode != http.StatusNotFound {
					body, _ := io.ReadAll(resp.Body)
					GinkgoWriter.Printf("Invalid image response status: %d, body: %s\n", resp.StatusCode, string(body))
				}

				// Contract test: must return 404 for invalid image names
				Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
			})
		})
	})
})