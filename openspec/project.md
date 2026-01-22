# Project Context

## Purpose
Provide a small generic in-memory cache with optional TTL handling for Go applications. Supports lazy creation, conditional insertion, and cleanup hooks for use across services.

## Tech Stack
- Go 1.24 with generics
- Standard library only; no third-party dependencies

## Project Conventions

### Code Style
Use idiomatic Go naming and gofmt formatting. golangci-lint can be run via `make lint` to enforce static analysis.

### Architecture Patterns
Single Go package exposing a thread-safe cache type. TTL handling is implemented with timers and cleanup routines that should be released by calling `Close` when finished.

### Testing Strategy
`go test ./...` exercises cache behavior and TTL expiration. Tests rely on standard library testing and should be run before tagging a release.

### Git Workflow
Lightweight GitHub-style flow: develop changes on feature branches, then tag releases with the `make tag` helper when ready to publish.

## Domain Context
Cache entries are keyed generically and can have per-item TTLs. Creating or adding helpers accept constructors to avoid duplicate work during concurrent access.

## Important Constraints
- Always call `Close` to stop TTL timers in long-running processes and avoid leaks.
- Cache is in-memory only; persistence is intentionally out of scope.

## External Dependencies
None; purely local in-memory functionality.
