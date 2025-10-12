# Repository Guidelines

## Project Structure & Module Organization
- `backend/` holds the Go service. Keep entry points in `cmd/`, cross-cutting logic under `internal/`, and domain aggregates within `internal/domain/`.
- `design_doc.md` and `user_prd.md` at the repository root track product context; add any new planning docs alongside them.
- Place generated artifacts (e.g., `sqlc`, `ogen`) inside `backend/internal/` folders that match their usage. Do not commit build outputs or local caches.

## Build, Test, and Development Commands
- Bootstrap: `cd backend && go mod tidy` keeps dependencies in sync; run it after adding imports.
- Build smoke test: `cd backend && go build ./...` should succeed on every branch.
- Runtime check: `cd backend && go run ./cmd/api` starts the HTTP server on the default port.
- Continuous integration uses Go 1.25 LTS; replicate locally with `GOTOOLCHAIN=go1.25.0` when regressions are suspected.

## Coding Style & Naming Conventions
- Format Go code with `gofmt` (or `go fmt ./...`); import grouping should follow `goimports`.
- Package names stay lowercase nouns (`review`, `generation`, `billing`). Files mirror the main type they expose (e.g., `review.go` for `Review` aggregate).
- Keep domain IDs close to their aggregates; shared identifiers live in a dedicated helper only when reused across bounded contexts.
- Document non-obvious rules with short comments above the relevant type or function.

## Testing Guidelines
- Preferred entry point is `go test ./...` from `backend/`. Organize fast unit tests alongside packages and mark integration suites with `_integration_test.go`.
- Add table-driven tests for validation logic (e.g., word scheduling, billing thresholds). Record decisions in the test name using the `Scenario/Expect` pattern.
- When adding new modules, include a smoke test to prevent accidental nil-pointer regressions even before infrastructure is wired up.

## Commit & Pull Request Guidelines
- Follow the existing history: short, imperative subjects (`Add`, `Fix`, `Refactor`) with additional detail in the body if needed.
- Branches should derive from `main`; rebase before opening a PR to satisfy branch protection.
- PR descriptions must state intent, outline manual/automated test results, and mention any follow-on tasks. Link to `design_doc.md` sections when architecture changes.
- Request at least one reviewer; if you lack merge rights, flag maintainers via GitHub assignment. Attach console output or screenshots when behavior changes.
