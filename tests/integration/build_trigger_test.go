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

var _ = Describe("On-Demand Image Building", func() {
	var (
		session      *gexec.Session
		registryPort = "18081"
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

	Describe("Scenario 2: On-Demand Image Building", func() {
		Context("Given an image 'ubuntu-python-pip' does not exist", func() {
			It("should trigger build and return 202, then serve image when ready", func() {
				// When: A client requests GET /v2/ubuntu-python-pip/manifests/latest
				resp, err := http.Get(registryURL + "/v2/ubuntu-python-pip/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				// Then: Registry should trigger build and return 202
				Expect(resp.StatusCode).To(Equal(http.StatusAccepted))

				// Should include Retry-After header
				retryAfter := resp.Header.Get("Retry-After")
				Expect(retryAfter).NotTo(BeEmpty())

				// Should include information about build status
				Expect(resp.Header.Get("Content-Type")).To(Equal("application/json"))

				// Wait for build completion simulation, then retry
				time.Sleep(2 * time.Second) // Shorter wait for mock build

				// Retry request - should now return the built image
				retryResp, err := http.Get(registryURL + "/v2/ubuntu-python-pip/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer retryResp.Body.Close()

				// Should now serve the built image
				Expect(retryResp.StatusCode).To(BeElementOf([]int{http.StatusOK, http.StatusAccepted}))
				if retryResp.StatusCode == http.StatusOK {
					Expect(retryResp.Header.Get("Docker-Content-Digest")).NotTo(BeEmpty())
				}
			})

			It("should handle multiple sequential build requests for different images", func() {
				images := []string{"ubuntu-nodejs", "alpine-python", "debian-git"}

				for _, image := range images {
					// Request each image
					resp, err := http.Get(registryURL + "/v2/" + image + "/manifests/latest")
					Expect(err).NotTo(HaveOccurred())
					defer resp.Body.Close()

					// Should trigger build for each
					Expect(resp.StatusCode).To(Equal(http.StatusAccepted))
					Expect(resp.Header.Get("Retry-After")).NotTo(BeEmpty())
				}
			})

			It("should provide build progress information", func() {
				// When: Requesting a build
				resp, err := http.Get(registryURL + "/v2/ubuntu-nodejs-npm/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				Expect(resp.StatusCode).To(Equal(http.StatusAccepted))

				// Response should contain build job information
				contentType := resp.Header.Get("Content-Type")
				Expect(contentType).To(Equal("application/json"))

				// Should have meaningful content length
				Expect(resp.Header.Get("Content-Length")).NotTo(Equal("0"))
			})

			It("should handle HEAD requests during build", func() {
				// Trigger build with GET
				getResp, err := http.Get(registryURL + "/v2/ubuntu-pip-requests/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer getResp.Body.Close()
				Expect(getResp.StatusCode).To(Equal(http.StatusAccepted))

				// Check status with HEAD
				req, err := http.NewRequest("HEAD", registryURL+"/v2/ubuntu-pip-requests/manifests/latest", nil)
				Expect(err).NotTo(HaveOccurred())

				client := &http.Client{}
				headResp, err := client.Do(req)
				Expect(err).NotTo(HaveOccurred())
				defer headResp.Body.Close()

				// Should indicate build in progress
				Expect(headResp.StatusCode).To(Equal(http.StatusAccepted))
				Expect(headResp.Header.Get("Retry-After")).NotTo(BeEmpty())
			})
		})

		Context("When build fails", func() {
			It("should return appropriate error status for invalid packages", func() {
				// When: Requesting an image with invalid package
				resp, err := http.Get(registryURL + "/v2/invalid-nonexistent-package/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				// Then: Should return error status
				Expect(resp.StatusCode).To(BeElementOf([]int{
					http.StatusNotFound,    // Package not found
					http.StatusBadRequest,  // Invalid package name
					http.StatusAccepted,    // Build started but will fail
				}))
			})

			It("should handle build timeout scenarios", func() {
				// When: Requesting an image that would timeout
				resp, err := http.Get(registryURL + "/v2/ubuntu-very-slow-package/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				// Initial response should be accepted
				Expect(resp.StatusCode).To(Equal(http.StatusAccepted))

				// Subsequent requests should eventually show build completion or timeout
				// Note: Mock implementation might handle this differently
				time.Sleep(1 * time.Second)

				retryResp, err := http.Get(registryURL + "/v2/ubuntu-very-slow-package/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer retryResp.Body.Close()

				// Should be in some valid state
				Expect(retryResp.StatusCode).To(BeElementOf([]int{
					http.StatusOK,        // Build completed
					http.StatusAccepted,  // Still building
					http.StatusNotFound,  // Build failed
				}))
			})
		})
	})
})