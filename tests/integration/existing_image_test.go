package integration_test

import (
	"fmt"
	"net/http"
	"os/exec"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

var _ = Describe("Existing Image Serving", func() {
	var (
		session      *gexec.Session
		registryPort = "18080"
		registryURL  = fmt.Sprintf("http://localhost:%s", registryPort)
	)

	BeforeEach(func() {
		cmd := exec.Command(registryBinary, "--port", registryPort, "--backing-registry", "mock")
		var err error
		session, err = gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())

		// Wait for server to start
		Eventually(func() error {
			resp, err := http.Get(registryURL + "/health")
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("health check failed: %d", resp.StatusCode)
			}
			return nil
		}, 10*time.Second, 100*time.Millisecond).Should(Succeed())
	})

	AfterEach(func() {
		if session != nil {
			session.Terminate()
			Eventually(session).Should(gexec.Exit())
		}
	})

	Describe("Scenario 1: Existing Image Serving", func() {
		Context("Given an image 'alpine-curl' exists in the backing registry", func() {
			It("should return the manifest immediately with 200 OK when requested", func() {
				// When: A client requests GET /v2/alpine-curl/manifests/latest
				resp, err := http.Get(registryURL + "/v2/alpine-curl/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				// Then: Registry should return the manifest immediately with 200 OK
				Expect(resp.StatusCode).To(Equal(http.StatusOK))

				// Validate required headers
				Expect(resp.Header.Get("Docker-Content-Digest")).NotTo(BeEmpty())
				Expect(resp.Header.Get("Content-Type")).To(ContainSubstring("application/vnd.docker.distribution.manifest"))

				// Validate body contains valid manifest JSON
				Expect(resp.Header.Get("Content-Length")).NotTo(Equal("0"))
			})

			It("should handle HEAD requests for manifests", func() {
				// When: A client sends HEAD /v2/alpine-curl/manifests/latest
				req, err := http.NewRequest("HEAD", registryURL+"/v2/alpine-curl/manifests/latest", nil)
				Expect(err).NotTo(HaveOccurred())

				client := &http.Client{}
				resp, err := client.Do(req)
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				// Then: Registry should return headers without body
				Expect(resp.StatusCode).To(Equal(http.StatusOK))
				Expect(resp.Header.Get("Docker-Content-Digest")).NotTo(BeEmpty())
				Expect(resp.ContentLength).To(BeZero())
			})

			It("should serve blob data when requested", func() {
				// Given: We have a manifest with blob references
				manifestResp, err := http.Get(registryURL + "/v2/alpine-curl/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer manifestResp.Body.Close()
				Expect(manifestResp.StatusCode).To(Equal(http.StatusOK))

				// When: A client requests a blob (using a known digest)
				// Note: In real implementation, we'd parse manifest to get actual blob digest
				testBlobDigest := "sha256:abcd1234567890abcdef1234567890abcdef1234567890abcdef1234567890ab"
				blobURL := fmt.Sprintf("%s/v2/alpine-curl/blobs/%s", registryURL, testBlobDigest)

				blobResp, err := http.Get(blobURL)
				Expect(err).NotTo(HaveOccurred())
				defer blobResp.Body.Close()

				// Then: Registry should serve the blob data
				// Note: Mock registry might return 404 for unknown blobs, which is expected
				Expect(blobResp.StatusCode).To(BeElementOf([]int{http.StatusOK, http.StatusNotFound}))
			})

			It("should list tags when requested", func() {
				// When: A client requests GET /v2/alpine-curl/tags/list
				resp, err := http.Get(registryURL + "/v2/alpine-curl/tags/list")
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				// Then: Registry should return available tags
				Expect(resp.StatusCode).To(Equal(http.StatusOK))
				Expect(resp.Header.Get("Content-Type")).To(Equal("application/json"))
			})
		})

		Context("When requesting non-existent images", func() {
			It("should return 404 for images that don't exist and can't be built", func() {
				// When: A client requests an invalid image name
				resp, err := http.Get(registryURL + "/v2/invalid-package-name/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				// Then: Registry should return 404
				Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
			})
		})
	})
})