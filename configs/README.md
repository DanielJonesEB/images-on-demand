# Configuration Examples

This directory contains example configuration files for different deployment scenarios of the On-Demand Container Registry.

## Configuration Files

### JSON Configuration Files

- **`development.json`** - Configuration for local development with mock services
- **`production.json`** - Production configuration using Docker Hub registry
- **`github-container-registry.json`** - Configuration for GitHub Container Registry (GHCR)

### Environment Configuration

- **`.env.example`** - Example environment variables file
  - Copy to `.env` and customize for your environment
  - Contains all configurable environment variables with explanations

### Deployment Files

- **`docker-compose.yml`** - Docker Compose setup with optional local registry
- **`kubernetes.yaml`** - Kubernetes deployment with ConfigMap, Secret, and Ingress

## Configuration Options

### Server Configuration
- `SERVER_HOST` - Host to bind the server (default: 0.0.0.0)
- `SERVER_PORT` - Port to listen on (default: 8080)
- `SERVER_READ_TIMEOUT` - HTTP read timeout in seconds (default: 30)
- `SERVER_WRITE_TIMEOUT` - HTTP write timeout in seconds (default: 30)
- `SERVER_IDLE_TIMEOUT` - HTTP idle timeout in seconds (default: 120)

### Registry Configuration
- `REGISTRY_TYPE` - Backend registry type: `mock`, `docker`, `ghcr`
- `REGISTRY_URL` - Registry URL (required for non-mock types)
- `REGISTRY_NAMESPACE` - Namespace/organization in the registry
- `REGISTRY_USERNAME` - Registry authentication username
- `REGISTRY_PASSWORD` - Registry authentication password/token

### Build Configuration
- `BUILD_SERVICE_TYPE` - Build service type: `mock`, `docker`
- `BUILD_TIMEOUT` - Build timeout in seconds (default: 300)
- `BUILD_RETRIES` - Number of build retries (default: 3)

### Logging Configuration
- `LOG_LEVEL` - Log level: `debug`, `info`, `warn`, `error`
- `LOG_FORMAT` - Log format: `text`, `json`

## Usage Examples

### Development Setup
```bash
# Use mock services for local development
export REGISTRY_TYPE=mock
export BUILD_SERVICE_TYPE=mock
export LOG_LEVEL=debug
./on-demand-registry
```

### Docker Hub Setup
```bash
# Configure for Docker Hub registry
export REGISTRY_TYPE=docker
export REGISTRY_URL=https://registry-1.docker.io
export REGISTRY_NAMESPACE=your-organization
export REGISTRY_USERNAME=your-docker-username
export REGISTRY_PASSWORD=your-docker-password
export BUILD_SERVICE_TYPE=docker
./on-demand-registry
```

### GitHub Container Registry Setup
```bash
# Configure for GitHub Container Registry
export REGISTRY_TYPE=ghcr
export REGISTRY_URL=https://ghcr.io
export REGISTRY_NAMESPACE=your-github-org
export REGISTRY_USERNAME=your-github-username
export REGISTRY_PASSWORD=your-github-token
export BUILD_SERVICE_TYPE=docker
./on-demand-registry
```

### Docker Compose
```bash
# Copy and customize environment file
cp .env.example .env
# Edit .env with your settings
docker-compose up -d
```

### Kubernetes
```bash
# Update the ConfigMap and Secret with your values
kubectl apply -f kubernetes.yaml
```

## Security Notes

- Never commit actual credentials to version control
- Use environment variables or secret management systems for sensitive data
- For GitHub Container Registry, use Personal Access Tokens with appropriate scopes
- For Docker Hub, consider using Access Tokens instead of passwords
- In Kubernetes, use proper RBAC and network policies

## Registry Types

### Mock Registry (`mock`)
- No external dependencies
- Simulates registry responses
- Useful for development and testing
- Does not perform actual image builds or registry operations

### Docker Registry (`docker`)
- Compatible with Docker Hub and Docker Registry v2 API
- Requires valid registry URL and credentials
- Supports pushing built images to the registry

### GitHub Container Registry (`ghcr`)
- GitHub's container registry service
- Requires GitHub Personal Access Token
- Uses GitHub organizations/users as namespaces