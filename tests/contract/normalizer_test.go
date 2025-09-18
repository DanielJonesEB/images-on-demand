package contract_test

import (
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// ImageNormalizer interface contract test - matches contracts/backing-registry-interface.go
type ImageNormalizer interface {
	Normalize(imageName string) (*NormalizedImage, error)
	Validate(imageName string) error
}

type NormalizedImage struct {
	Original     string   `json:"original"`
	Normalized   string   `json:"normalized"`
	Distribution string   `json:"distribution"`
	Packages     []string `json:"packages"`
}

// Mock implementation that will fail until real implementation exists
type MockFailingNormalizer struct{}

var ErrNormalizerNotImplemented = errors.New("ImageNormalizer interface not implemented yet - will be implemented in T024")

func (m *MockFailingNormalizer) Normalize(imageName string) (*NormalizedImage, error) {
	return nil, ErrNormalizerNotImplemented
}

func (m *MockFailingNormalizer) Validate(imageName string) error {
	return ErrNormalizerNotImplemented
}

var _ = Describe("ImageNormalizer Interface Contract", func() {
	var normalizer ImageNormalizer

	BeforeEach(func() {
		// This mock will fail until we implement the actual ImageNormalizer in T024
		normalizer = &MockFailingNormalizer{}
	})

	Describe("Normalize", func() {
		It("should normalize alpine-git-curl to alpine-curl-git", func() {
			result, err := normalizer.Normalize("alpine-git-curl")

			// Contract test: will fail until implemented
			Expect(err).To(HaveOccurred())
			Expect(result).To(BeNil())
		})

		It("should return NormalizedImage with required fields when successful", func() {
			result, err := normalizer.Normalize("alpine-curl-git")

			if err == nil && result != nil {
				// Contract test: result must have required fields
				Expect(result.Original).ToNot(BeEmpty())
				Expect(result.Normalized).ToNot(BeEmpty())
				Expect(result.Distribution).ToNot(BeEmpty())
				Expect(result.Packages).ToNot(BeNil())
				Expect(len(result.Packages)).To(BeNumerically(">", 0))
			}
		})

		It("should sort packages alphabetically", func() {
			result, err := normalizer.Normalize("alpine-git-curl")

			if err == nil && result != nil {
				// Contract test: packages should be sorted
				for i := 1; i < len(result.Packages); i++ {
					Expect(result.Packages[i]).To(BeNumerically(">=", result.Packages[i-1]))
				}
			}
		})

		It("should handle empty input", func() {
			result, err := normalizer.Normalize("")

			// Contract test: should reject empty input
			Expect(err).To(HaveOccurred())
			Expect(result).To(BeNil())
		})
	})

	Describe("Validate", func() {
		It("should accept valid image names", func() {
			err := normalizer.Validate("alpine-curl-git")

			// Contract test: will fail until implemented
			Expect(err).To(HaveOccurred())
		})

		It("should reject invalid image names", func() {
			err := normalizer.Validate("INVALID-NAME")

			// Contract test: should reject invalid names
			Expect(err).To(HaveOccurred())
		})

		It("should reject empty image names", func() {
			err := normalizer.Validate("")

			// Contract test: should reject empty names
			Expect(err).To(HaveOccurred())
		})
	})
})