# Repository Guidelines

## Project Structure & Module Organization
- `backend/` — Go API service (handlers, `sqlc` queries under `internal/db`, background workers in `internal/jobs`).
- `app/` — Flutter client (`lib/` for features, `test/` for widget/unit specs, `assets/` for localization strings).
- `docs/` — Product references such as `user_prd.md` and `design_doc.md`; keep architectural updates here. Add supporting figures under `docs/assets/`.
- Root configuration: `go.mod`, `pubspec.yaml`, `.env.example`, and generator configs (`sqlc.yaml`, `ogen.yaml`).

## Build, Test, and Development Commands
- Go API: `go run ./cmd/api` starts the development server with hot reload via `air` if installed.
- SQL layer: `sqlc generate` refreshes typed query code after editing migrations.
- Flutter app: `flutter run --flavor dev` launches on the default emulator; use `flutter pub get` before the first run.
- Combined lint: `make lint` (or run `golangci-lint run ./...` and `flutter analyze`) to ensure style compliance before pushing.

## Coding Style & Naming Conventions
- Go: format with `gofmt`/`goimports`; package names should stay lowercase and descriptive (`review`, `generation`).
- Dart: enforce `dart format` and prefer UpperCamelCase for classes, lowerCamelCase for methods/fields.
- Files follow feature-first naming (`review_session_controller.dart`, `generation_job_service.go`).

## Testing Guidelines
- Backend: `go test ./...` must pass; integration tests live under `backend/test/` with `_integration_test.go` suffix.
- Flutter: `flutter test` for unit/widget specs; golden tests store snapshots in `app/test/goldens/`.
- Aim for ≥80% coverage on core packages (`internal/review`, `lib/features/review`). Record gaps in PR notes when unavoidable.

## Commit & Pull Request Guidelines
- Use conventional prefixes (`feat:`, `fix:`, `docs:`) and keep subject lines ≤72 characters.
- Rebase onto `main` before opening a PR; describe scope, testing performed, and any follow-up tickets.
- Attach screenshots or screen recordings for UI-affecting changes; include API contract diffs when `ogen` schema changes.

## Tooling & Automation Notes
- Regenerate OpenAPI stubs with `ogen --config ogen.yaml api.yaml`; commit the generated code to keep CI reproducible.
- Database migrations live under `backend/migrations/`; run `golang-migrate up` locally before pushing.
- Secrets stay out of the repo—populate `.env.local` and rely on platform-specific secret stores in production.
