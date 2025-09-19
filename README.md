# On-Demand Container Registry

An OCI-compliant container registry that builds images on-demand when they don't exist in the backing registry.

## Features

- **On-demand building**: Automatically builds container images when requested
- **Image normalization**: `alpine-git-curl` and `alpine-curl-git` resolve to the same image
- **Interchangeable backends**: Support for mock, Docker registry, and GitHub Container Registry
- **Concurrent request handling**: Multiple requests for the same image share a single build
- **Read-only OCI interface**: Implements OCI distribution specification (read operations only)

## Quick Start

```bash
# Build the registry
go build -o bin/registry ./cmd/registry

# Run with mock backend
./bin/registry --config=configs/dev-mock.yaml

# Test the registry
curl http://localhost:8080/v2/
curl http://localhost:8080/v2/alpine-curl/manifests/latest
```

## Project Structure

```
├── cmd/registry/          # Main application entry point
├── src/
│   ├── models/           # Data models (ImageRequest, BuildJob, etc.)
│   ├── services/         # Business logic (normalizer, coordinator, etc.)
│   ├── cli/              # Command-line interface
│   └── lib/              # Shared utilities (config, server, etc.)
├── tests/
│   ├── contract/         # Contract tests for interfaces
│   ├── integration/      # End-to-end tests
│   └── unit/             # Unit tests
└── configs/              # Configuration files
```

## Development

See [quickstart guide](specs/001-an-on-demand/quickstart.md) for detailed development instructions.

## Testing

```bash
# Run all tests
go test ./... -v

# Run specific test suites
go test ./tests/contract/... -v      # Contract tests
go test ./tests/integration/... -v   # Integration tests
go test ./tests/unit/... -v          # Unit tests
```

## Configuration

The registry supports multiple backing registry types:

- **Mock**: For development and testing
- **Docker Registry**: Local Docker registry
- **GitHub Container Registry**: Production deployment

See `configs/` directory for example configurations.