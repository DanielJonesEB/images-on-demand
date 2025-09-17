# On-Demand Container Registry - Claude Code Context

## Project Overview
An on-demand container registry that implements the OCI registry interface (read-only) to serve pre-built images with normalized naming (distro-package1-package2). When images don't exist, it triggers external builds and caches results in a backing registry.

## Technical Stack
- **Language**: Golang (latest stable)
- **Testing**: Ginkgo and Gomega for BDD testing
- **Architecture**: Stateless service with interchangeable backing registries
- **Platform**: Linux server (containerized)

## Key Requirements
- Implement read-only OCI container registry interface
- Normalize image names (sort and deduplicate packages)
- Check backing registry before triggering builds
- Prevent duplicate builds for concurrent requests
- Support interchangeable backing registries (mock → Docker → GitHub Container Registry)
- Support interchangeable build strategies

## Project Structure
```
src/
├── models/          # Data models (ImageRequest, BuildJob, etc.)
├── services/        # Core business logic
├── cli/            # Command-line interface
└── lib/            # Shared utilities

tests/
├── contract/       # Interface contract tests
├── integration/    # End-to-end tests with binary
└── unit/          # Component unit tests
```

## Current Phase
**Phase 1 Complete**: Design and contracts defined
- Data model documented in `specs/001-an-on-demand/data-model.md`
- OCI API contract in `specs/001-an-on-demand/contracts/oci-registry-api.yaml`
- Go interfaces in `specs/001-an-on-demand/contracts/backing-registry-interface.go`
- Quickstart guide in `specs/001-an-on-demand/quickstart.md`

**Next**: Generate implementation tasks with `/tasks` command

## Core Entities
- **ImageRequest**: User request with normalization
- **ContainerImage**: Image in backing registry
- **BuildJob**: Active/completed build operation
- **BackingRegistry**: Interface for registry operations
- **BuildService**: Interface for image building

## Key Features
- Name normalization: `alpine-git-curl` → `alpine-curl-git`
- Concurrent request deduplication
- Progressive backend support (mock → local → cloud)
- Comprehensive logging and monitoring
- BDD testing with real HTTP requests

## Development Guidelines
- TDD approach: tests first, implementation second
- Contract tests for all interfaces
- Integration tests against built binary
- No local state storage - idempotent operations only