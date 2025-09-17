# Data Model

## Core Entities

### ImageRequest
Represents a user's request for a container image.
- **Fields**:
  - `OriginalName`: string - The image name as requested by user (e.g., "alpine-git-curl")
  - `NormalizedName`: string - The sorted, deduplicated name (e.g., "alpine-curl-git")
  - `Distribution`: string - Base distribution (e.g., "alpine", "ubuntu")
  - `Packages`: []string - Sorted list of package names
  - `RequestID`: string - Unique identifier for tracking
  - `Timestamp`: time.Time - When request was received

- **Validation Rules**:
  - OriginalName must match pattern: `^[a-z]+(-[a-z0-9]+)*$`
  - Distribution must be from supported list
  - Packages must be non-empty and from valid package managers
  - RequestID must be unique per request

- **Relationships**:
  - Maps to BuildJob when image needs to be built
  - Maps to ContainerImage when serving existing images

### ContainerImage
Represents a container image in the backing registry.
- **Fields**:
  - `Name`: string - Normalized image name
  - `Registry`: string - Backing registry location
  - `Digest`: string - Image digest for integrity
  - `Manifest`: []byte - OCI manifest data
  - `Size`: int64 - Image size in bytes
  - `CreatedAt`: time.Time - When image was created
  - `LastAccessed`: time.Time - When last served

- **Validation Rules**:
  - Name must be normalized format
  - Digest must be valid SHA256
  - Manifest must be valid OCI format
  - Size must be positive

- **State Transitions**:
  - `NotFound` → `Building` (when build initiated)
  - `Building` → `Available` (when build completes)
  - `Available` → `Available` (when served to users)

### BuildJob
Represents an active or completed image build operation.
- **Fields**:
  - `JobID`: string - Unique build identifier
  - `ImageName`: string - Normalized name being built
  - `Status`: BuildStatus - Current build state
  - `StartedAt`: time.Time - When build began
  - `CompletedAt`: *time.Time - When build finished (nil if active)
  - `Error`: string - Error message if build failed
  - `WaitingRequests`: []string - Request IDs waiting for this build

- **Validation Rules**:
  - JobID must be unique
  - Status must be valid enum value
  - StartedAt must be set
  - CompletedAt only set when Status is terminal

- **State Transitions**:
  - `Pending` → `Running` (when build starts)
  - `Running` → `Completed` (successful build)
  - `Running` → `Failed` (build error)
  - No transitions from terminal states

### BuildStatus
Enumeration of build states.
- **Values**:
  - `Pending`: Build queued but not started
  - `Running`: Build in progress
  - `Completed`: Build finished successfully
  - `Failed`: Build encountered error

### Package
Represents an installable software package.
- **Fields**:
  - `Name`: string - Package name
  - `Manager`: PackageManager - Which package manager provides it
  - `Version`: string - Available version (optional)
  - `Description`: string - Package description

- **Validation Rules**:
  - Name must be valid for the package manager
  - Manager must be supported
  - Version must follow manager's format if specified

### PackageManager
Enumeration of supported package managers.
- **Values**:
  - `APK`: Alpine Linux package manager
  - `APT`: Debian/Ubuntu package manager
  - `YUM`: Red Hat/CentOS package manager (future)
  - `DNF`: Fedora package manager (future)

### Distribution
Represents a base container distribution.
- **Fields**:
  - `Name`: string - Distribution name (e.g., "alpine", "ubuntu")
  - `PackageManager`: PackageManager - Default package manager
  - `BaseImage`: string - Docker base image reference
  - `Supported`: bool - Whether currently supported

- **Validation Rules**:
  - Name must be lowercase alphanumeric
  - PackageManager must match distribution
  - BaseImage must be valid container reference

## Entity Relationships

```
ImageRequest ──────► ContainerImage
     │                    │
     │                    │
     ▼                    │
BuildJob ─────────────────┘
     │
     ▼
Package ◄──── PackageManager
     │
     ▼
Distribution
```

## Data Flow

1. **Image Request**: User requests image → ImageRequest created with normalization
2. **Cache Check**: Check if ContainerImage exists in backing registry
3. **Build Trigger**: If not found, create BuildJob and queue build
4. **Build Execution**: External builder creates image with specified packages
5. **Result Caching**: New ContainerImage stored in backing registry
6. **Image Serving**: ContainerImage manifest served to user

## Concurrency Considerations

- Multiple ImageRequests for same normalized name share single BuildJob
- BuildJob.WaitingRequests tracks all requests waiting for build completion
- No persistent state - all entities reconstructed from external systems on startup
- Thread-safe access patterns required for shared BuildJob state