package contract_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Manifest GET API Contract", func() {
	var (
		server *httptest.Server
		client *http.Client
	)

	BeforeEach(func() {
		// This will fail until we implement the actual handler in T030
		server = httptest.NewServer(http.NotFoundHandler())
		client = &http.Client{}
	})

	AfterEach(func() {
		server.Close()
	})

	Describe("GET /v2/{name}/manifests/{reference}", func() {
		Context("when image exists in backing registry", func() {
			It("should return 200 OK with valid manifest and required headers", func() {
				req, err := http.NewRequest("GET", server.URL+"/v2/alpine-curl-git/manifests/latest", nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// Contract test: must return 200 status
				Expect(resp.StatusCode).To(Equal(http.StatusOK))

				// Contract test: must include Content-Type header
				contentType := resp.Header.Get("Content-Type")
				Expect(contentType).To(Or(
					Equal("application/vnd.docker.distribution.manifest.v2+json"),
					Equal("application/vnd.oci.image.manifest.v1+json"),
				))

				// Contract test: must include Docker-Content-Digest header
				digest := resp.Header.Get("Docker-Content-Digest")
				Expect(digest).To(MatchRegexp(`^sha256:[a-f0-9]{64}$`))

				// Contract test: response body must be valid JSON manifest
				body, err := io.ReadAll(resp.Body)
				Expect(err).ToNot(HaveOccurred())

				var manifest map[string]interface{}
				err = json.Unmarshal(body, &manifest)
				Expect(err).ToNot(HaveOccurred())

				// Contract test: manifest must have required OCI fields
				Expect(manifest).To(HaveKey("schemaVersion"))
				Expect(manifest).To(HaveKey("mediaType"))
				Expect(manifest).To(HaveKey("config"))
				Expect(manifest).To(HaveKey("layers"))
			})
		})

		Context("when image is being built", func() {
			It("should return 202 Accepted with Retry-After header", func() {
				req, err := http.NewRequest("GET", server.URL+"/v2/alpine-building/manifests/latest", nil)
				Expect(err).ToNot(HaveOccurred())

				resp, err := client.Do(req)
				Expect(err).ToNot(HaveOccurred())
				defer resp.Body.Close()

				// This test expects 202 when building
				Expect(resp.StatusCode).To(Equal(http.StatusAccepted))

				// Contract test: must include Retry-After header when building
				retryAfter := resp.Header.Get("Retry-After")
				Expect(retryAfter).ToNot(BeEmpty())
			})
		})

		Context("when image does not exist", func() {
			It("should return 404 Not Found with error details", func() {
				req, err := http.NewRequest("GET", server.URL+"/v2/nonexistent-image/manifests/latest", nil)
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

				Expect(errorResp).To(HaveKey("code"))
				Expect(errorResp).To(HaveKey("message"))
			})
		})
	})
})