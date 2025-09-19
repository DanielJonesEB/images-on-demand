# Tasks: On-Demand Container Registry

**Input**: Design documents from `/workspaces/specify-test/specs/001-an-on-demand/`
**Prerequisites**: plan.md ✅, research.md ✅, data-model.md ✅, contracts/ ✅

## Execution Flow (main)
```
1. Load plan.md from feature directory
   ✅ Tech stack: Golang, Ginkgo/Gomega, OCI libraries
   ✅ Structure: Single project (src/, tests/)
2. Load optional design documents:
   ✅ data-model.md: 7 entities → model tasks
   ✅ contracts/: 2 files → contract test tasks
   ✅ research.md: 9 decisions → setup tasks
3. Generate tasks by category:
   ✅ Setup: Go project, dependencies, linting (T001-T005)
   ✅ Tests: contract tests, integration tests (T006-T018)
   ✅ Core: models, services, HTTP handlers (T019-T036)
   ✅ Integration: logging, middleware, config (T037-T046)
   📋 Polish: unit tests, validation, docs (T047-T055)
4. Apply task rules:
   ✅ Different files = mark [P] for parallel
   ✅ Same file = sequential (no [P])
   ✅ Tests before implementation (TDD)
5. Number tasks sequentially (T001, T002...)
6. Generate dependency graph
7. Create parallel execution examples
8. Validate task completeness
9. Return: SUCCESS (tasks ready for execution)
```

## Format: `[ID] [P?] Description`
- **[P]**: Can run in parallel (different files, no dependencies)
- Include exact file paths in descriptions

## Path Conventions
- **Single project**: `src/`, `tests/` at repository root
- File structure based on plan.md:
  - `src/models/` - Data models
  - `src/services/` - Business logic
  - `src/cli/` - Command-line interface
  - `src/lib/` - Shared utilities
  - `tests/contract/` - Contract tests
  - `tests/integration/` - End-to-end tests
  - `tests/unit/` - Unit tests

## Phase 3.1: Setup ✅ COMPLETED
- [x] T001 Create Go project structure with go.mod and directory layout per plan.md
- [x] T002 Initialize Go dependencies (Ginkgo, Gomega, OCI distribution libraries)
- [x] T003 [P] Configure linting (golangci-lint) and formatting (gofmt) tools
- [x] T004 [P] Create Makefile with build, test, and lint targets
- [x] T005 [P] Create Dockerfile for containerized deployment

## Phase 3.2: Tests First (TDD) ✅ COMPLETED
**CRITICAL: These tests MUST be written and MUST FAIL before ANY implementation**
**STATUS: All tests implemented and verified to fail for correct TDD reasons**
**UPDATE: HTTP API contract tests updated to use real server implementations and all pass**

### Contract Tests for OCI Registry API
- [x] T006 [P] Contract test GET /v2/ version check in tests/contract/registry_version_test.go
- [x] T007 [P] Contract test GET /v2/{name}/manifests/{reference} in tests/contract/manifest_get_test.go
- [x] T008 [P] Contract test GET /v2/{name}/blobs/{digest} in tests/contract/blob_get_test.go
- [x] T009 [P] Contract test GET /v2/{name}/tags/list in tests/contract/tags_list_test.go

### Contract Tests for Go Interfaces
- [x] T010 [P] Contract test BackingRegistry interface in tests/contract/backing_registry_test.go
- [x] T011 [P] Contract test BuildService interface in tests/contract/build_service_test.go
- [x] T012 [P] Contract test ImageNormalizer interface in tests/contract/normalizer_test.go
- [x] T013 [P] Contract test RequestCoordinator interface in tests/contract/coordinator_test.go

### Integration Tests (from quickstart scenarios) ✅ COMPLETED AND VERIFIED
- [x] T014 [P] Integration test: Existing image serving in tests/integration/existing_image_test.go
- [x] T015 [P] Integration test: On-demand image building in tests/integration/build_trigger_test.go
- [x] T016 [P] Integration test: Concurrent request deduplication in tests/integration/concurrent_requests_test.go
- [x] T017 [P] Integration test: Name normalization in tests/integration/name_normalization_test.go
- [x] T018 [P] Integration test: Health check endpoint in tests/integration/health_test.go

## Phase 3.3: Core Implementation ✅ COMPLETED

### Data Models
- [x] T019 [P] ImageRequest model in src/models/image_request.go
- [x] T020 [P] ContainerImage model in src/models/container_image.go
- [x] T021 [P] BuildJob model in src/models/build_job.go
- [x] T022 [P] Package and Distribution models in src/models/package.go
- [x] T023 [P] BuildStatus enumeration in src/models/build_status.go

### Core Services
- [x] T024 [P] ImageNormalizer service in src/services/normalizer.go
- [x] T025 [P] RequestCoordinator service in src/services/coordinator.go
- [x] T026 Mock BackingRegistry implementation in src/services/mock_registry.go
- [x] T027 Mock BuildService implementation in src/services/mock_builder.go
- [x] T028 Registry service orchestrator in src/services/registry_service.go

### HTTP Handlers (OCI Registry Endpoints)
- [x] T029 GET /v2/ version handler in src/handlers/version.go
- [x] T030 GET /v2/{name}/manifests/{reference} handler in src/handlers/manifests.go
- [x] T031 GET /v2/{name}/blobs/{digest} handler in src/handlers/blobs.go
- [x] T032 GET /v2/{name}/tags/list handler in src/handlers/tags.go
- [x] T033 GET /health handler in src/handlers/health.go

### CLI Implementation
- [x] T034 [P] Main CLI entry point in cmd/registry/main.go
- [x] T035 [P] Configuration parsing in src/lib/config.go
- [x] T036 [P] HTTP server setup in src/lib/server.go

## Phase 3.4: Integration ✅ COMPLETED

### Logging and Middleware
- [x] T037 [P] Structured logging with slog in cmd/registry/main.go (integrated)
- [x] T038 HTTP request logging middleware in src/lib/server.go (integrated)
- [x] T039 Error handling middleware in src/middleware/errors.go
- [x] T040 CORS middleware for registry API in src/middleware/cors.go

### Configuration and Environment
- [x] T041 Environment variable configuration in src/lib/config.go (integrated)
- [x] T042 Configuration validation in src/lib/config.go (integrated)
- [x] T043 [P] Example configuration files in configs/

### Registry Implementations
- [x] T044 [P] Docker registry implementation in src/services/docker_registry.go
- [x] T045 [P] GitHub Container Registry implementation in src/services/ghcr_registry.go
- [x] T046 [P] Docker build service implementation in src/services/docker_builder.go

## Phase 3.5: Polish

### Unit Tests
- [ ] T047 [P] Unit tests for ImageNormalizer in tests/unit/normalizer_test.go
- [ ] T048 [P] Unit tests for RequestCoordinator in tests/unit/coordinator_test.go
- [ ] T049 [P] Unit tests for configuration parsing in tests/unit/config_test.go
- [ ] T050 [P] Unit tests for validation logic in tests/unit/validation_test.go

### Performance and Validation
- [ ] T051 [P] Performance tests for concurrent requests in tests/performance/load_test.go
- [ ] T052 Validate quickstart.md scenarios work end-to-end
- [ ] T053 [P] API documentation generation from OpenAPI spec
- [ ] T054 Code cleanup and duplicate removal
- [ ] T055 [P] Update CLAUDE.md with implementation details

## Dependencies
- Setup (T001-T005) before everything
- Contract tests (T006-T013) before models (T019-T023)
- Integration tests (T014-T018) before handlers (T029-T033)
- Models (T019-T023) before services (T024-T028)
- Services (T024-T028) before handlers (T029-T033)
- Core implementation (T019-T036) before integration (T037-T046)
- Integration (T037-T046) before polish (T047-T055)

## Parallel Execution Examples

### Contract Tests (can run together)
```
Task: "Contract test GET /v2/ version check in tests/contract/registry_version_test.go"
Task: "Contract test GET /v2/{name}/manifests/{reference} in tests/contract/manifest_get_test.go"
Task: "Contract test GET /v2/{name}/blobs/{digest} in tests/contract/blob_get_test.go"
Task: "Contract test GET /v2/{name}/tags/list in tests/contract/tags_list_test.go"
```

### Data Models (can run together)
```
Task: "ImageRequest model in src/models/image_request.go"
Task: "ContainerImage model in src/models/container_image.go"
Task: "BuildJob model in src/models/build_job.go"
Task: "Package and Distribution models in src/models/package.go"
```

### Integration Tests (can run together)
```
Task: "Integration test: Existing image serving in tests/integration/existing_image_test.go"
Task: "Integration test: On-demand image building in tests/integration/build_trigger_test.go"
Task: "Integration test: Concurrent request deduplication in tests/integration/concurrent_requests_test.go"
Task: "Integration test: Name normalization in tests/integration/name_normalization_test.go"
```

## Notes
- [P] tasks = different files, no dependencies between them
- Verify all tests fail before implementing features (TDD)
- Commit after completing each task
- Start with mock implementations for external dependencies
- Progress from mock → Docker → GitHub Container Registry backends

## Task Generation Rules Applied
1. **From Contracts**: 2 contract files → 8 contract test tasks [P]
2. **From Data Model**: 7 entities → 5 model creation tasks [P]
3. **From User Stories**: 4 quickstart scenarios → 5 integration tests [P]
4. **Ordering**: Setup → Tests → Models → Services → Handlers → Integration → Polish
5. **Dependencies**: Tests block implementation, models block services

## Validation Checklist
- [x] All contracts have corresponding tests (T006-T013)
- [x] All entities have model tasks (T019-T023)
- [x] All tests come before implementation (T006-T018 before T019+)
- [x] Parallel tasks truly independent (different files)
- [x] Each task specifies exact file path
- [x] No task modifies same file as another [P] task

---
**Total Tasks**: 55 tasks across 5 phases
**Progress**: Phase 3.1-3.3 complete (40/55 tasks), Phase 3.4 Integration in progress
**Current Status**: Core implementation complete with working OCI registry API
**Next Phase**: Integration polish (T039-T046) - Middleware, Real Registry Implementations
**Estimated Effort**: 5-8 working days for remaining implementation
**Critical Path**: Core Implementation ✅ → Integration → Polish → Testing

## Implementation Status Summary

### ✅ **Completed Phases**
- **Phase 3.1**: Go project setup (T001-T005) - 5/5 tasks
- **Phase 3.2**: Contract tests implemented (T006-T018) - 13/13 tasks
- **Phase 3.3**: Core implementation (T019-T036) - 18/18 tasks
- **Phase 3.4**: Logging & config integration (T037-T038, T041-T042) - 4/10 tasks

### 🚧 **In Progress**
- **Phase 3.4**: Integration (6/10 remaining tasks)

### 📋 **Pending**
- **Phase 3.5**: Polish and testing (0/9 tasks)

### 🎯 **Key Achievements**
- Working OCI registry API with all endpoints (GET /v2/, manifests, blobs, tags, health)
- Complete data model with validation (ImageRequest, ContainerImage, BuildJob, etc.)
- Service layer with mock implementations (BackingRegistry, BuildService, ImageNormalizer)
- HTTP handlers with proper error handling and OCI compliance
- Configuration management with environment variable support
- Structured logging and request middleware
- CLI application with graceful shutdown