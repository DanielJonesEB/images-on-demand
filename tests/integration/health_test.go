package integration_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

var _ = Describe("Health Check Endpoint", func() {
	var (
		session      *gexec.Session
		registryPort = "18084"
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

	Describe("Health Check Endpoint", func() {
		Context("When the registry is running normally", func() {
			It("should return 200 OK with health status", func() {
				// When: A client requests GET /health
				resp, err := http.Get(registryURL + "/health")
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				// Then: Should return 200 OK
				Expect(resp.StatusCode).To(Equal(http.StatusOK))

				// Should have correct content type
				Expect(resp.Header.Get("Content-Type")).To(Equal("application/json"))

				// Should have meaningful response body
				var healthStatus map[string]interface{}
				err = json.NewDecoder(resp.Body).Decode(&healthStatus)
				Expect(err).NotTo(HaveOccurred())

				// Should contain basic health information
				Expect(healthStatus["status"]).To(Equal("ok"))
				Expect(healthStatus["service"]).To(Equal("on-demand-container-registry"))

				// May contain additional health details
				if timestamp, exists := healthStatus["timestamp"]; exists {
					Expect(timestamp).NotTo(BeEmpty())
				}

				if version, exists := healthStatus["version"]; exists {
					Expect(version).NotTo(BeEmpty())
				}
			})

			It("should handle HEAD requests to health endpoint", func() {
				// When: A client sends HEAD /health
				req, err := http.NewRequest("HEAD", registryURL+"/health", nil)
				Expect(err).NotTo(HaveOccurred())

				client := &http.Client{}
				resp, err := client.Do(req)
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				// Then: Should return 200 OK with headers but no body
				Expect(resp.StatusCode).To(Equal(http.StatusOK))
				Expect(resp.Header.Get("Content-Type")).To(Equal("application/json"))
				Expect(resp.ContentLength).To(BeZero())
			})

			It("should respond quickly to health checks", func() {
				// When: Multiple rapid health checks are made
				numChecks := 10
				maxDuration := 2 * time.Second

				start := time.Now()

				for i := 0; i < numChecks; i++ {
					resp, err := http.Get(registryURL + "/health")
					Expect(err).NotTo(HaveOccurred())
					defer resp.Body.Close()
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
				}

				duration := time.Since(start)

				// Then: Should complete quickly
				Expect(duration).To(BeNumerically("<", maxDuration))
			})

			It("should include health status of backing services", func() {
				// When: Requesting health status
				resp, err := http.Get(registryURL + "/health")
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				Expect(resp.StatusCode).To(Equal(http.StatusOK))

				var healthStatus map[string]interface{}
				err = json.NewDecoder(resp.Body).Decode(&healthStatus)
				Expect(err).NotTo(HaveOccurred())

				// Then: Should include backing service status
				if checks, exists := healthStatus["checks"]; exists {
					checksMap := checks.(map[string]interface{})

					// Should include backing registry status
					if backingRegistry, exists := checksMap["backing_registry"]; exists {
						backingMap := backingRegistry.(map[string]interface{})
						Expect(backingMap["status"]).To(BeElementOf([]string{"ok", "error"}))
					}

					// Should include build service status
					if buildService, exists := checksMap["build_service"]; exists {
						buildMap := buildService.(map[string]interface{})
						Expect(buildMap["status"]).To(BeElementOf([]string{"ok", "error"}))
					}
				}
			})
		})

		Context("OCI Registry Version Endpoint", func() {
			It("should return proper OCI registry version response", func() {
				// When: A client requests GET /v2/
				resp, err := http.Get(registryURL + "/v2/")
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				// Then: Should return 200 OK with OCI registry headers
				Expect(resp.StatusCode).To(Equal(http.StatusOK))

				// Should have required OCI registry header
				apiVersion := resp.Header.Get("Docker-Distribution-API-Version")
				Expect(apiVersion).To(Equal("registry/2.0"))

				// Should have empty body or minimal JSON
				contentLength := resp.Header.Get("Content-Length")
				if contentLength != "0" {
					// If there's content, it should be valid JSON
					var versionInfo map[string]interface{}
					err = json.NewDecoder(resp.Body).Decode(&versionInfo)
					Expect(err).NotTo(HaveOccurred())
				}
			})

			It("should handle HEAD requests to version endpoint", func() {
				// When: A client sends HEAD /v2/
				req, err := http.NewRequest("HEAD", registryURL+"/v2/", nil)
				Expect(err).NotTo(HaveOccurred())

				client := &http.Client{}
				resp, err := client.Do(req)
				Expect(err).NotTo(HaveOccurred())
				defer resp.Body.Close()

				// Then: Should return headers without body
				Expect(resp.StatusCode).To(Equal(http.StatusOK))
				Expect(resp.Header.Get("Docker-Distribution-API-Version")).To(Equal("registry/2.0"))
				Expect(resp.ContentLength).To(BeZero())
			})
		})
	})
})