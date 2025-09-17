# Phase 0: Research & Technology Decisions

## OCI Registry Interface Implementation

**Decision**: Use Go's OCI distribution library and implement read-only registry endpoints
**Rationale**:
- OCI distribution provides standard registry interface implementation
- Go has excellent container ecosystem support
- Read-only operations simplify security and avoid state management
**Alternatives considered**:
- Docker Registry V2 API directly: More complex, less standardized
- Custom HTTP handlers: Would require reimplementing OCI compliance

## Image Name Normalization Strategy

**Decision**: Implement a normalization service that sorts and deduplicates package names
**Rationale**:
- Ensures `alpine-curl-git` and `alpine-git-curl` resolve to same image
- Reduces storage duplication in backing registry
- Predictable image naming for caching strategies
**Alternatives considered**:
- Hash-based naming: Less human-readable, harder to debug
- No normalization: Would result in duplicate images for equivalent requests

## Backing Registry Abstraction

**Decision**: Create interface for backing registry operations with multiple implementations
**Rationale**:
- Supports progression from mock → local Docker registry → GitHub Container Registry
- Allows testing without external dependencies
- Enables deployment flexibility
**Alternatives considered**:
- Single implementation: Would require major refactoring for different backends
- Runtime configuration only: Less type-safe, harder to test

## Build Strategy Abstraction

**Decision**: Create interface for image building with pluggable implementations
**Rationale**:
- Separates registry logic from build logic
- Allows different build approaches (Docker, Buildah, cloud services)
- Enables testing with mock builders
**Alternatives considered**:
- Embedded build logic: Would violate single responsibility principle
- External service only: Would complicate local development/testing

## Concurrent Request Handling

**Decision**: Implement request deduplication using Go channels and sync primitives
**Rationale**:
- Prevents multiple builds of same image when requests arrive simultaneously
- Go's concurrency primitives are well-suited for this pattern
- Maintains request isolation while sharing build results
**Alternatives considered**:
- Mutex-based locking: More complex state management
- External queue system: Adds infrastructure dependency

## Testing Strategy

**Decision**: Multi-level testing with Ginkgo/Gomega
1. Unit tests for individual components
2. Integration tests against real binary with HTTP requests
3. Contract tests for backing registry interfaces
**Rationale**:
- Ginkgo provides BDD-style test organization
- Binary testing ensures end-to-end functionality
- Contract testing validates interface implementations
**Alternatives considered**:
- Standard Go testing: Less expressive for complex scenarios
- Mock-only testing: Wouldn't catch integration issues

## Configuration Management

**Decision**: Environment variable configuration with validation
**Rationale**:
- Standard for containerized applications
- Easy to override in different environments
- No configuration files to manage
**Alternatives considered**:
- Configuration files: More complex deployment
- CLI flags only: Less suitable for containerized deployment

## Logging Strategy

**Decision**: Structured logging with configurable levels using standard Go log/slog
**Rationale**:
- Requirement from spec (FR-011) for configurable verbosity
- Structured logs support monitoring and debugging
- Standard library reduces dependencies
**Alternatives considered**:
- Third-party logging libraries: Additional dependencies
- Simple print statements: Insufficient for production monitoring

## Error Handling

**Decision**: Implement comprehensive error wrapping and HTTP status mapping
**Rationale**:
- OCI registry clients expect specific error responses
- Proper error propagation aids debugging
- HTTP status codes must match registry API expectations
**Alternatives considered**:
- Generic error responses: Poor client experience
- Panic-based error handling: Not suitable for server applications

## Package Manager Support

**Decision**: Start with Alpine (apk) and Ubuntu (apt) package managers
**Rationale**:
- Covers most common base distributions
- Well-documented package APIs
- Extensible design for adding more package managers
**Alternatives considered**:
- Single package manager: Limited usefulness
- All package managers at once: Increases initial complexity