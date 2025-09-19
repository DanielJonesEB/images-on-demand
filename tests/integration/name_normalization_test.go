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

var _ = Describe("Name Normalization", func() {
	var (
		session      *gexec.Session
		registryPort = "18083"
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

	Describe("Scenario 4: Name Normalization", func() {
		Context("Given clients request equivalent but differently ordered package names", func() {
			It("should resolve both alpine-git-curl and alpine-curl-git to the same underlying image", func() {
				// When: Clients request both alpine-git-curl and alpine-curl-git
				resp1, err := http.Get(registryURL + "/v2/alpine-git-curl/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer resp1.Body.Close()

				resp2, err := http.Get(registryURL + "/v2/alpine-curl-git/manifests/latest")
				Expect(err).NotTo(HaveOccurred())
				defer resp2.Body.Close()

				// Then: Both should resolve to the same underlying image
				// Both should return the same status (either both building or both exist)
				Expect(resp1.StatusCode).To(Equal(resp2.StatusCode))

				if resp1.StatusCode == http.StatusOK {
					// If images exist, digests should be identical
					digest1 := resp1.Header.Get("Docker-Content-Digest")
					digest2 := resp2.Header.Get("Docker-Content-Digest")

					Expect(digest1).NotTo(BeEmpty())
					Expect(digest2).NotTo(BeEmpty())
					Expect(digest1).To(Equal(digest2), "Digests should be identical for normalized names")
				} else if resp1.StatusCode == http.StatusAccepted {
					// If builds are triggered, they should have same Retry-After
					retryAfter1 := resp1.Header.Get("Retry-After")
					retryAfter2 := resp2.Header.Get("Retry-After")

					Expect(retryAfter1).NotTo(BeEmpty())
					Expect(retryAfter2).NotTo(BeEmpty())
					Expect(retryAfter1).To(Equal(retryAfter2), "Same build should be triggered for normalized names")
				}
			})

			It("should normalize more complex package combinations", func() {
				// Test different orderings of the same packages
				variations := []string{
					"ubuntu-python-git-curl",
					"ubuntu-curl-python-git",
					"ubuntu-git-curl-python",
					"ubuntu-python-curl-git",
				}

				var responses []*http.Response
				var digests []string

				// Request all variations
				for _, variation := range variations {
					resp, err := http.Get(registryURL + "/v2/" + variation + "/manifests/latest")
					Expect(err).NotTo(HaveOccurred())
					responses = append(responses, resp)

					if resp.StatusCode == http.StatusOK {
						digest := resp.Header.Get("Docker-Content-Digest")
						Expect(digest).NotTo(BeEmpty())
						digests = append(digests, digest)
					} else if resp.StatusCode == http.StatusAccepted {
						// All should have same Retry-After for same normalized build
						retryAfter := resp.Header.Get("Retry-After")
						Expect(retryAfter).NotTo(BeEmpty())
					}
				}

				// Clean up responses
				for _, resp := range responses {
					resp.Body.Close()
				}

				// All responses should have same status
				firstStatus := responses[0].StatusCode
				for i, resp := range responses {
					Expect(resp.StatusCode).To(Equal(firstStatus),
						fmt.Sprintf("Variation %s should have same status as first", variations[i]))
				}

				// If we got digests, they should all be identical
				if len(digests) > 0 {
					firstDigest := digests[0]
					for i, digest := range digests {
						Expect(digest).To(Equal(firstDigest),
							fmt.Sprintf("Variation %s should have same digest", variations[i]))
					}
				}
			})

			It("should handle normalization with duplicate packages", func() {
				// Test cases where packages are duplicated (should be deduplicated)
				testCases := []struct {
					input    string
					expected string // what it should normalize to
				}{
					{"alpine-curl-curl", "alpine-curl"},
					{"ubuntu-git-python-git", "ubuntu-git-python"},
					{"alpine-curl-git-curl-git", "alpine-curl-git"},
				}

				for _, testCase := range testCases {
					// Request the image with duplicates
					resp, err := http.Get(registryURL + "/v2/" + testCase.input + "/manifests/latest")
					Expect(err).NotTo(HaveOccurred())
					defer resp.Body.Close()

					// Should get a valid response (either building or existing)
					Expect(resp.StatusCode).To(BeElementOf([]int{http.StatusOK, http.StatusAccepted}))

					// Now request the expected normalized version
					expectedResp, err := http.Get(registryURL + "/v2/" + testCase.expected + "/manifests/latest")
					Expect(err).NotTo(HaveOccurred())
					defer expectedResp.Body.Close()

					// Should get the same response
					Expect(expectedResp.StatusCode).To(Equal(resp.StatusCode))

					if resp.StatusCode == http.StatusOK {
						originalDigest := resp.Header.Get("Docker-Content-Digest")
						expectedDigest := expectedResp.Header.Get("Docker-Content-Digest")
						Expect(originalDigest).To(Equal(expectedDigest),
							fmt.Sprintf("%s should normalize to %s", testCase.input, testCase.expected))
					}
				}
			})
		})
	})
})