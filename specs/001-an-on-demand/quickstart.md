# Quickstart Guide

This guide walks through setting up and testing the on-demand container registry from development to production.

## Prerequisites

- Go 1.21+ installed
- Docker installed and running
- Make installed (optional, for convenience commands)

## Development Setup

### 1. Clone and Build

```bash
git clone <repository-url>
cd on-demand-container-registry
go mod tidy
go build -o bin/registry ./cmd/registry
```

### 2. Run Tests

```bash
# Run all tests
go test ./... -v

# Run only unit tests
go test ./internal/... -v

# Run integration tests (requires Docker)
go test ./tests/integration/... -v
```

### 3. Start Development Server

```bash
# With mock backing registry (no external dependencies)
./bin/registry --config=configs/dev-mock.yaml

# Server starts on http://localhost:8080
# Check health: curl http://localhost:8080/health
```

## Testing the Registry

### 1. Basic Health Check

```bash
# Verify registry is running
curl -i http://localhost:8080/v2/

# Expected response:
# HTTP/1.1 200 OK
# Docker-Distribution-API-Version: registry/2.0
```

### 2. Request an Image (that exists)

```bash
# Request alpine with curl (assuming it exists in backing registry)
curl -i http://localhost:8080/v2/alpine-curl/manifests/latest

# Expected: 200 OK with manifest JSON
```

### 3. Request an Image (that needs building)

```bash
# Request alpine with git and curl (likely needs building)
curl -i http://localhost:8080/v2/alpine-curl-git/manifests/latest

# Expected: 202 Accepted (build in progress)
# Retry after a few seconds to get the manifest
```

### 4. Test Name Normalization

```bash
# These should resolve to the same image:
curl http://localhost:8080/v2/alpine-git-curl/manifests/latest
curl http://localhost:8080/v2/alpine-curl-git/manifests/latest

# Both should return the same Docker-Content-Digest header
```

## Integration Test Scenarios

### Scenario 1: Existing Image Serving

**Given**: An image `alpine-curl` exists in the backing registry
**When**: A client requests `GET /v2/alpine-curl/manifests/latest`
**Then**: Registry should return the manifest immediately with 200 OK

```bash
# Test command
curl -i http://localhost:8080/v2/alpine-curl/manifests/latest

# Validation
# - Status: 200 OK
# - Header: Docker-Content-Digest present
# - Body: Valid OCI manifest JSON
```

### Scenario 2: On-Demand Image Building

**Given**: An image `ubuntu-python-pip` does not exist
**When**: A client requests `GET /v2/ubuntu-python-pip/manifests/latest`
**Then**: Registry should trigger build and return 202, then serve image when ready

```bash
# Initial request (triggers build)
curl -i http://localhost:8080/v2/ubuntu-python-pip/manifests/latest
# Expected: 202 Accepted, Retry-After: 30

# Wait for build completion, then retry
sleep 30
curl -i http://localhost:8080/v2/ubuntu-python-pip/manifests/latest
# Expected: 200 OK with manifest
```

### Scenario 3: Concurrent Request Deduplication

**Given**: Multiple clients request the same non-existing image simultaneously
**When**: All clients request `GET /v2/alpine-git-python/manifests/latest`
**Then**: Only one build should be triggered, all clients should receive the result

```bash
# Simulate concurrent requests (run in parallel)
curl -i http://localhost:8080/v2/alpine-git-python/manifests/latest &
curl -i http://localhost:8080/v2/alpine-git-python/manifests/latest &
curl -i http://localhost:8080/v2/alpine-git-python/manifests/latest &
wait

# Validation: Check logs show only one build triggered
```

### Scenario 4: Name Normalization

**Given**: Clients request equivalent but differently ordered package names
**When**: Clients request both `alpine-git-curl` and `alpine-curl-git`
**Then**: Both should resolve to the same underlying image

```bash
# Request with different package orders
DIGEST1=$(curl -s -I http://localhost:8080/v2/alpine-git-curl/manifests/latest | grep Docker-Content-Digest | cut -d' ' -f2)
DIGEST2=$(curl -s -I http://localhost:8080/v2/alpine-curl-git/manifests/latest | grep Docker-Content-Digest | cut -d' ' -f2)

# Validation: Digests should be identical
[ "$DIGEST1" = "$DIGEST2" ] && echo "✅ Normalization working" || echo "❌ Normalization failed"
```

## Environment Configurations

### Development (Mock Backend)

```yaml
# configs/dev-mock.yaml
registry:
  port: 8080
  backing_registry:
    type: mock
  build_service:
    type: mock
    build_delay: 5s
logging:
  level: debug
```

### Local Docker Registry

```yaml
# configs/dev-docker.yaml
registry:
  port: 8080
  backing_registry:
    type: docker
    url: localhost:5000
  build_service:
    type: docker
    builder_image: alpine/build:latest
logging:
  level: info
```

### Production (GitHub Container Registry)

```yaml
# configs/prod-ghcr.yaml
registry:
  port: 8080
  backing_registry:
    type: ghcr
    url: ghcr.io
    namespace: myorg/on-demand-images
    token_file: /etc/secrets/ghcr-token
  build_service:
    type: cloud_build
    project_id: my-project
logging:
  level: warn
```

## Docker Testing

### 1. Build Container Image

```bash
docker build -t on-demand-registry:latest .
```

### 2. Run with Docker Compose

```yaml
# docker-compose.yml
version: '3.8'
services:
  registry:
    image: on-demand-registry:latest
    ports:
      - "8080:8080"
    environment:
      - REGISTRY_CONFIG=/app/configs/dev-mock.yaml
    volumes:
      - ./configs:/app/configs:ro

  # Optional: Local Docker registry for testing
  docker-registry:
    image: registry:2
    ports:
      - "5000:5000"
```

```bash
docker-compose up -d
```

### 3. Test Docker Client Integration

```bash
# Configure docker to use our registry
echo '{"insecure-registries": ["localhost:8080"]}' | sudo tee /etc/docker/daemon.json
sudo systemctl restart docker

# Try pulling an image through our registry
docker pull localhost:8080/alpine-curl:latest
```

## Monitoring and Debugging

### View Logs

```bash
# Development
./bin/registry --config=configs/dev-mock.yaml --log-level=debug

# Docker
docker logs on-demand-registry
```

### Check Metrics

```bash
# Prometheus metrics
curl http://localhost:8080/metrics

# Health status with details
curl http://localhost:8080/health
```

### Common Issues

1. **Build timeouts**: Increase `build_service.timeout` in config
2. **Backing registry connection**: Check network and credentials
3. **Package not found**: Verify package exists in distribution's package manager
4. **Memory issues**: Monitor build service resource usage

## Next Steps

1. **Production Deployment**: Use Kubernetes manifests in `deploy/`
2. **Monitoring Setup**: Configure Prometheus and Grafana
3. **Scaling**: Add multiple registry instances behind load balancer
4. **Security**: Configure HTTPS and authentication
5. **Performance**: Enable caching and CDN integration