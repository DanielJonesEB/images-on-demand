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
**Phase 3.2 Complete**: Contract tests implemented and verified failing, ready for Phase 3.3 (Core Implementation)

### Completed Phases
- **Phase 1**: Design and contracts defined ✅
- **Phase 3.1**: Go project setup ✅ (T001-T005 completed)
- **Phase 3.2**: Contract tests implemented ✅ (T006-T013 completed)

### Current Phase 3.3: Core Implementation
**CRITICAL**: Now that tests are failing, implement functionality to make them pass
- Contract tests for OCI Registry API ✅ (T006-T009 completed)
- Contract tests for Go interfaces ✅ (T010-T013 completed)
- Integration tests from quickstart scenarios (T014-T018) *Ready with gexec*

### Task Status
See detailed task breakdown and status in `specs/001-an-on-demand/tasks.md`
- **Total**: 55 tasks across 5 phases
- **Progress**: Phases 3.1-3.2 complete, Phase 3.3 ready to start
- **Next**: Implement core data models and services (T019-T036)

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

## Spec-Kit Structure
This project uses spec-kit methodology for structured development:

### Specifications (`specs/001-an-on-demand/`)
- `plan.md` - Technical architecture and implementation plan
- `research.md` - Technology decisions and research findings
- `data-model.md` - Core entities and relationships
- `quickstart.md` - User scenarios and examples
- `tasks.md` - **Generated task breakdown (55 tasks)** 📋
- `contracts/` - API specifications and Go interfaces
  - `oci-registry-api.yaml` - OpenAPI spec for OCI registry endpoints
  - `backing-registry-interface.go` - Go interface contracts

### Automation (`.specify/`)
- `scripts/bash/` - Development automation scripts
- `templates/` - Code generation templates
- `memory/` - Constitutional development guidelines

## Development Guidelines
- **TDD approach**: tests first, implementation second
- **Task-driven**: Follow `specs/001-an-on-demand/tasks.md` sequence
- Contract tests for all interfaces
- Integration tests against built binary
- No local state storage - idempotent operations only