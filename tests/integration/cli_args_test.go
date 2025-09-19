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

var _ = Describe("CLI Arguments", func() {
	var session *gexec.Session

	AfterEach(func() {
		if session != nil {
			session.Terminate()
			Eventually(session).Should(gexec.Exit())
		}
	})

	Describe("--port argument", func() {
		It("should start server on specified port", func() {
			testPort := "19001"
			testURL := fmt.Sprintf("http://localhost:%s", testPort)

			// Start server with custom port
			cmd := exec.Command(registryBinary, "--port", testPort, "--backing-registry", "mock")
			var err error
			session, err = gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())

			// Wait for server to start and verify it's on the correct port
			Eventually(func() error {
				resp, err := http.Get(testURL + "/health")
				if err != nil {
					return err
				}
				defer resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					return fmt.Errorf("health check failed: %d", resp.StatusCode)
				}
				return nil
			}, 10*time.Second, 100*time.Millisecond).Should(Succeed())

			// Verify OCI registry endpoint works on the custom port
			resp, err := http.Get(testURL + "/v2/")
			Expect(err).NotTo(HaveOccurred())
			defer resp.Body.Close()
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
		})

		It("should fail with invalid port", func() {
			// Test with invalid port (too high)
			cmd := exec.Command(registryBinary, "--port", "99999", "--backing-registry", "mock")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())

			// Should exit with error
			Eventually(session).Should(gexec.Exit())
			Expect(session.ExitCode()).NotTo(Equal(0))
		})

		It("should fail with non-numeric port", func() {
			// Test with non-numeric port
			cmd := exec.Command(registryBinary, "--port", "invalid", "--backing-registry", "mock")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())

			// Should exit with error
			Eventually(session).Should(gexec.Exit())
			Expect(session.ExitCode()).NotTo(Equal(0))
		})
	})

	Describe("--backing-registry argument", func() {
		It("should accept mock registry type", func() {
			testPort := "19002"
			testURL := fmt.Sprintf("http://localhost:%s", testPort)

			// Start server with mock backing registry
			cmd := exec.Command(registryBinary, "--port", testPort, "--backing-registry", "mock")
			var err error
			session, err = gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())

			// Wait for server to start
			Eventually(func() error {
				resp, err := http.Get(testURL + "/health")
				if err != nil {
					return err
				}
				defer resp.Body.Close()
				return nil
			}, 10*time.Second, 100*time.Millisecond).Should(Succeed())

			// Verify mock registry is working by triggering a build
			resp, err := http.Get(testURL + "/v2/alpine-test-package/manifests/latest")
			Expect(err).NotTo(HaveOccurred())
			defer resp.Body.Close()

			// Should get either 200 (immediate response with our bypass) or 202 (async build)
			Expect(resp.StatusCode).To(BeElementOf([]int{http.StatusOK, http.StatusAccepted}))
		})

		It("should accept docker registry type", func() {
			testPort := "19003"

			// Start server with docker backing registry (should start even without Docker)
			cmd := exec.Command(registryBinary, "--port", testPort, "--backing-registry", "docker")
			var err error
			session, err = gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())

			// Should start successfully (even if Docker functionality may not work)
			time.Sleep(1 * time.Second)
			Expect(session).NotTo(gexec.Exit(), "Server should start with docker registry type")
		})

		It("should accept ghcr registry type", func() {
			testPort := "19004"

			// Start server with GHCR backing registry
			cmd := exec.Command(registryBinary, "--port", testPort, "--backing-registry", "ghcr")
			var err error
			session, err = gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())

			// Should start successfully (even if GHCR functionality may not work without credentials)
			time.Sleep(1 * time.Second)
			Expect(session).NotTo(gexec.Exit(), "Server should start with ghcr registry type")
		})

		It("should fail with invalid registry type", func() {
			// Test with invalid registry type
			cmd := exec.Command(registryBinary, "--port", "19005", "--backing-registry", "invalid")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())

			// Should exit with error
			Eventually(session).Should(gexec.Exit())
			Expect(session.ExitCode()).NotTo(Equal(0))
		})
	})

	Describe("Combined arguments", func() {
		It("should work with both --port and --backing-registry", func() {
			testPort := "19006"
			testURL := fmt.Sprintf("http://localhost:%s", testPort)

			// Start server with both custom port and registry type
			cmd := exec.Command(registryBinary, "--port", testPort, "--backing-registry", "mock")
			var err error
			session, err = gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())

			// Wait for server to start
			Eventually(func() error {
				resp, err := http.Get(testURL + "/health")
				if err != nil {
					return err
				}
				defer resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					return fmt.Errorf("health check failed: %d", resp.StatusCode)
				}
				return nil
			}, 10*time.Second, 100*time.Millisecond).Should(Succeed())

			// Verify both arguments took effect by testing functionality
			resp, err := http.Get(testURL + "/v2/")
			Expect(err).NotTo(HaveOccurred())
			defer resp.Body.Close()
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
		})

		It("should override environment variables", func() {
			testPort := "19007"
			testURL := fmt.Sprintf("http://localhost:%s", testPort)

			// Set environment variables that should be overridden
			cmd := exec.Command(registryBinary, "--port", testPort, "--backing-registry", "mock")
			cmd.Env = append(cmd.Env, "SERVER_PORT=8080", "REGISTRY_TYPE=docker")

			var err error
			session, err = gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())

			// Verify server starts on CLI-specified port (not env var port)
			Eventually(func() error {
				resp, err := http.Get(testURL + "/health")
				if err != nil {
					return err
				}
				defer resp.Body.Close()
				return nil
			}, 10*time.Second, 100*time.Millisecond).Should(Succeed())

			// Verify default port is NOT being used
			_, err = http.Get("http://localhost:8080/health")
			Expect(err).To(HaveOccurred(), "Server should not be running on default port 8080")
		})
	})

	Describe("--help argument", func() {
		It("should display help and exit successfully", func() {
			cmd := exec.Command(registryBinary, "--help")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())

			// Should exit successfully
			Eventually(session).Should(gexec.Exit(0))

			// Should contain usage information
			output := string(session.Out.Contents())
			Expect(output).To(ContainSubstring("Usage:"))
			Expect(output).To(ContainSubstring("-port"))
			Expect(output).To(ContainSubstring("-backing-registry"))
			Expect(output).To(ContainSubstring("On-Demand Container Registry"))
		})
	})
})