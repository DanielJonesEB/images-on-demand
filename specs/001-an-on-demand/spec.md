# Feature Specification: On-Demand Container Registry

**Feature Branch**: `001-an-on-demand`
**Created**: 2025-09-17
**Status**: Draft
**Input**: User description: "An on-demand container registry. It should implement the OCI container registry interface, but only read-only operations. Image names are of the form distro-package1-package2. The package names after the distro are sorted and deduplicated. The registry will check another (backing) registry to see if an image with the normalised name exists - if it does, our registry will request it and serve it. If it does not exist our registry will call an external component that builds the image, then pushes it to the backing registry. The intention is to avoid many developers around the world all building very similar minimal images: things like alpine + curl; alpine + git; alpine + git + curl; and so on. There's a lot of duplicated effort. Eventually we will add a feature to automatically update the images whenever a new package is released. All installable packages must be from package managers."

## Execution Flow (main)
```
1. Parse user description from Input
   � If empty: ERROR "No feature description provided"
2. Extract key concepts from description
   � Identify: actors, actions, data, constraints
3. For each unclear aspect:
   � Mark with [NEEDS CLARIFICATION: specific question]
4. Fill User Scenarios & Testing section
   � If no clear user flow: ERROR "Cannot determine user scenarios"
5. Generate Functional Requirements
   � Each requirement must be testable
   � Mark ambiguous requirements
6. Identify Key Entities (if data involved)
7. Run Review Checklist
   � If any [NEEDS CLARIFICATION]: WARN "Spec has uncertainties"
   � If implementation details found: ERROR "Remove tech details"
8. Return: SUCCESS (spec ready for planning)
```

---

## � Quick Guidelines
-  Focus on WHAT users need and WHY
- L Avoid HOW to implement (no tech stack, APIs, code structure)
- =e Written for business stakeholders, not developers

### Section Requirements
- **Mandatory sections**: Must be completed for every feature
- **Optional sections**: Include only when relevant to the feature
- When a section doesn't apply, remove it entirely (don't leave as "N/A")

### For AI Generation
When creating this spec from a user prompt:
1. **Mark all ambiguities**: Use [NEEDS CLARIFICATION: specific question] for any assumption you'd need to make
2. **Don't guess**: If the prompt doesn't specify something (e.g., "login system" without auth method), mark it
3. **Think like a tester**: Every vague requirement should fail the "testable and unambiguous" checklist item
4. **Common underspecified areas**:
   - User types and permissions
   - Data retention/deletion policies
   - Performance targets and scale
   - Error handling behaviors
   - Integration requirements
   - Security/compliance needs

---

## User Scenarios & Testing *(mandatory)*

### Primary User Story
As a developer, I need to pull pre-built container images containing specific combinations of a base distribution and packages (e.g., alpine with curl and git) so that I can avoid the time and resources required to build these common combinations myself, while ensuring I always get the latest available versions.

### Acceptance Scenarios
1. **Given** a developer requests an image `alpine-curl-git`, **When** the image exists in the backing registry, **Then** the registry serves the existing image immediately
2. **Given** a developer requests an image `ubuntu-python-pip`, **When** the image doesn't exist in the backing registry, **Then** the registry triggers image building, waits for completion, and serves the newly built image
3. **Given** a developer requests an image `alpine-git-curl`, **When** this is equivalent to an existing `alpine-curl-git` image (packages sorted and deduplicated), **Then** the registry serves the existing normalized image
4. **Given** multiple developers request the same non-existing image simultaneously, **When** the image build is in progress, **Then** all requests wait for the same build to complete rather than triggering multiple builds

### Edge Cases
- What happens when the external build component fails to create an image?
- How does the system handle requests for packages that don't exist in the package managers?
- What happens when the backing registry is unavailable?
- How does the system handle malformed image name requests?

## Requirements *(mandatory)*

### Functional Requirements
- **FR-001**: System MUST implement read-only OCI container registry interface operations
- **FR-002**: System MUST accept image names in the format `distro-package1-package2-...packageN`
- **FR-003**: System MUST sort and deduplicate package names in image requests to create normalized image names
- **FR-004**: System MUST check the backing registry for existing images using normalized names before triggering builds
- **FR-005**: System MUST serve existing images directly from the backing registry when available
- **FR-006**: System MUST trigger external image building when requested images don't exist in the backing registry
- **FR-007**: System MUST wait for image builds to complete before serving newly created images
- **FR-008**: System MUST only allow packages from recognized package managers
- **FR-009**: System MUST prevent duplicate builds of the same image when multiple concurrent requests occur
- **FR-011**: System MUST offer logging at configurable levels of verbosity. Each HTTP request should be logged along with parameters before any further processing.

### Key Entities *(include if feature involves data)*
- **Container Image**: Represents a built container with a specific distribution and package combination, identified by normalized name
- **Image Request**: Represents a user's request for a specific image, including original and normalized names
- **Build Job**: Represents an active or completed image build operation, with status and metadata
- **Package**: Represents an installable software package from a supported package manager
- **Distribution**: Represents a base container distribution (e.g., alpine, ubuntu)

---

## Review & Acceptance Checklist
*GATE: Automated checks run during main() execution*

### Content Quality
- [ ] No implementation details (languages, frameworks, APIs)
- [ ] Focused on user value and business needs
- [ ] Written for non-technical stakeholders
- [ ] All mandatory sections completed

### Requirement Completeness
- [ ] No [NEEDS CLARIFICATION] markers remain
- [ ] Requirements are testable and unambiguous
- [ ] Success criteria are measurable
- [ ] Scope is clearly bounded
- [ ] Dependencies and assumptions identified

---

## Execution Status
*Updated by main() during processing*

- [x] User description parsed
- [x] Key concepts extracted
- [x] Ambiguities marked
- [x] User scenarios defined
- [x] Requirements generated
- [x] Entities identified
- [ ] Review checklist passed

---
