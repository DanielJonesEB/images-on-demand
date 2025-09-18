package contract_test

import (
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Registry Version API Contract", func() {
	var (
		server *httptest.Server
		client *http.Client
	)

	BeforeEach(func() {
		// This will fail until we implement the actual handler in T029
		server = httptest.NewServer(http.NotFoundHandler())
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
})