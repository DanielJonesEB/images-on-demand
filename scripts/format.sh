#!/bin/bash
set -e

echo "Running Go formatting and linting..."

# Format all Go files
echo "1. Running gofmt..."
gofmt -w -s .

# Run goimports if available
if command -v goimports &> /dev/null; then
    echo "2. Running goimports..."
    goimports -w -local on-demand-container-registry .
else
    echo "2. goimports not found, skipping..."
fi

# Run golangci-lint if available
if command -v golangci-lint &> /dev/null; then
    echo "3. Running golangci-lint..."
    golangci-lint run ./...
else
    echo "3. golangci-lint not found, skipping..."
    echo "   Install with: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b \$(go env GOPATH)/bin v1.54.2"
fi

echo "Formatting and linting complete!"