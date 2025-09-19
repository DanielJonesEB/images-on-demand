# [PROJECT_NAME] Constitution
<!-- Example: Spec Constitution, TaskFlow Constitution, etc. -->

## Core Principles

### Commit messages

The first line of a commit message describes what the system now does, not what we did

### Git hygiene

Never commit binaries. Never stage and commit files unrelated to the current change.

### Code layering

The architecture should generally follow: gateway (interacting with the outside world, eg CLI or HTTP), orchestration (what things to call in what order), business logic (things that do things), services (things that interact with data or external APIs). Code 'lower down' should not have dependencies on the things that called it.

### Task completion

A task is not complete if tests are failing when they should pass.

## Testing

### Test selection

Selective execution of tests must be done using features of the test framework and the test executor. Do not use environment variables to toggle tests.

### Required env vars

If an integration test requires and env var which is not set, fail fast and alert the user that it should have been set. Do not use defaults, and do not skip the test.

## Logging

### Logging verbosity

Favour frameworks that allow configurable verbosity (eg info, debug, trace)

### Entrypoint logging

Log when entering the system, for instance when first handling an HTTP request handler, and log parameters.

## Exception handling

### Catch, log, rethrow

Use the catch and rethrow paradigm, even if it's not idiomatic Golang. Log too.
