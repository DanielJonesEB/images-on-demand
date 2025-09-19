package integration_test

import (
	"fmt"
	"net/http"
	"os/exec"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

var _ = Describe("Concurrent Request Deduplication", func() {
	var (
		session      *gexec.Session
		registryPort = "18082"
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

	Describe("Scenario 3: Concurrent Request Deduplication", func() {
		Context("Given multiple clients request the same non-existing image simultaneously", func() {
			It("should trigger only one build and serve all clients the result", func() {
				imageName := "alpine-git-python"
				numConcurrentRequests := 5

				// Create channels to collect results
				responses := make(chan *http.Response, numConcurrentRequests)
				errors := make(chan error, numConcurrentRequests)
				var wg sync.WaitGroup

				// Launch concurrent requests
				for i := 0; i < numConcurrentRequests; i++ {
					wg.Add(1)
					go func(clientID int) {
						defer GinkgoRecover()
						defer wg.Done()

						client := &http.Client{Timeout: 10 * time.Second}
						resp, err := client.Get(registryURL + "/v2/" + imageName + "/manifests/latest")
						if err != nil {
							errors <- fmt.Errorf("client %d: %v", clientID, err)
							return
						}
						responses <- resp
					}(i)
				}

				// Wait for all requests to complete
				wg.Wait()
				close(responses)
				close(errors)

				// Check for errors
				for err := range errors {
					Fail(fmt.Sprintf("Request failed: %v", err))
				}

				// Collect all responses
				var allResponses []*http.Response
				for resp := range responses {
					allResponses = append(allResponses, resp)
				}

				// All requests should have received a response
				Expect(allResponses).To(HaveLen(numConcurrentRequests))

				// All responses should be either 202 (build triggered) or 200 (build completed)
				for i, resp := range allResponses {
					defer resp.Body.Close()
					Expect(resp.StatusCode).To(BeElementOf([]int{http.StatusOK, http.StatusAccepted}),
						fmt.Sprintf("Response %d had unexpected status", i))
				}

				// If some responses are 202, verify they have consistent Retry-After headers
				var retryAfterValues []string
				for _, resp := range allResponses {
					if resp.StatusCode == http.StatusAccepted {
						retryAfter := resp.Header.Get("Retry-After")
						Expect(retryAfter).NotTo(BeEmpty())
						retryAfterValues = append(retryAfterValues, retryAfter)
					}
				}

				// All Retry-After values should be the same (indicating same build job)
				if len(retryAfterValues) > 1 {
					firstValue := retryAfterValues[0]
					for _, value := range retryAfterValues[1:] {
						Expect(value).To(Equal(firstValue), "All concurrent requests should reference the same build")
					}
				}
			})

			It("should handle concurrent requests for different images independently", func() {
				imageNames := []string{
					"alpine-curl-git",
					"ubuntu-python-pip",
					"alpine-nodejs-npm",
				}
				numConcurrentPerImage := 3

				responses := make(chan *http.Response, len(imageNames)*numConcurrentPerImage)
				errors := make(chan error, len(imageNames)*numConcurrentPerImage)
				var wg sync.WaitGroup

				// Launch concurrent requests for each image
				for _, imageName := range imageNames {
					for i := 0; i < numConcurrentPerImage; i++ {
						wg.Add(1)
						go func(img string, clientID int) {
							defer GinkgoRecover()
							defer wg.Done()

							client := &http.Client{Timeout: 10 * time.Second}
							resp, err := client.Get(registryURL + "/v2/" + img + "/manifests/latest")
							if err != nil {
								errors <- fmt.Errorf("client %d for %s: %v", clientID, img, err)
								return
							}
							responses <- resp
						}(imageName, i)
					}
				}

				// Wait for all requests
				wg.Wait()
				close(responses)
				close(errors)

				// Check for errors
				for err := range errors {
					Fail(fmt.Sprintf("Request failed: %v", err))
				}

				// Collect and verify responses
				var allResponses []*http.Response
				for resp := range responses {
					allResponses = append(allResponses, resp)
				}

				Expect(allResponses).To(HaveLen(len(imageNames) * numConcurrentPerImage))

				// All should be valid responses
				for _, resp := range allResponses {
					defer resp.Body.Close()
					Expect(resp.StatusCode).To(BeElementOf([]int{http.StatusOK, http.StatusAccepted}))
				}
			})

			It("should handle race conditions between first request and subsequent requests", func() {
				imageName := "ubuntu-build-race-test"

				// Send first request
				firstResp, err := http.Get(registryURL + "/v2/" + imageName + "/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer firstResp.Body.Close()

				// Should trigger build
				Expect(firstResp.StatusCode).To(Equal(http.StatusAccepted))

				// Immediately send several more requests while build is in progress
				var wg sync.WaitGroup
				numFollowupRequests := 3
				responses := make(chan *http.Response, numFollowupRequests)

				for i := 0; i < numFollowupRequests; i++ {
					wg.Add(1)
					go func() {
						defer GinkgoRecover()
						defer wg.Done()

						resp, err := http.Get(registryURL + "/v2/" + imageName + "/manifests/latest")
						Expect(err).NotTo(HaveOccurred())
						responses <- resp
					}()
				}

				wg.Wait()
				close(responses)

				// All follow-up requests should also get 202 with same Retry-After
				firstRetryAfter := firstResp.Header.Get("Retry-After")
				for resp := range responses {
					defer resp.Body.Close()
					Expect(resp.StatusCode).To(Equal(http.StatusAccepted))
					Expect(resp.Header.Get("Retry-After")).To(Equal(firstRetryAfter))
				}
			})
		})
	})
})