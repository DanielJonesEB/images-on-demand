package models

import (
	"fmt"
	"regexp"
	"time"
)

type ImageRequest struct {
	OriginalName   string    `json:"originalName"`
	NormalizedName string    `json:"normalizedName"`
	Distribution   string    `json:"distribution"`
	Packages       []string  `json:"packages"`
	RequestID      string    `json:"requestId"`
	Timestamp      time.Time `json:"timestamp"`
}

var validImageNamePattern = regexp.MustCompile(`^[a-z]+(-[a-z0-9]+)*$`)

func NewImageRequest(originalName string, requestID string) *ImageRequest {
	return &ImageRequest{
		OriginalName:   originalName,
		NormalizedName: "",
		Distribution:   "",
		Packages:       []string{},
		RequestID:      requestID,
		Timestamp:      time.Now(),
	}
}

func (ir *ImageRequest) Validate() error {
	if ir.OriginalName == "" {
		return fmt.Errorf("original name is required")
	}

	if !validImageNamePattern.MatchString(ir.OriginalName) {
		return fmt.Errorf("original name must match pattern ^[a-z]+(-[a-z0-9]+)*$")
	}

	if ir.Distribution == "" {
		return fmt.Errorf("distribution is required")
	}

	if len(ir.Packages) == 0 {
		return fmt.Errorf("packages must be non-empty")
	}

	if ir.RequestID == "" {
		return fmt.Errorf("request ID is required")
	}

	return nil
}

func (ir *ImageRequest) SetNormalizedFields(normalizedName, distribution string, packages []string) {
	ir.NormalizedName = normalizedName
	ir.Distribution = distribution
	ir.Packages = packages
}