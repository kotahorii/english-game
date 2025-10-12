# Project Overview
- Purpose: mobile vocab-review app where users register unknown English words and review them via game-like sessions.
- Key docs: `user_prd.md` (user PRD), `design_doc.md` (technical design), `AGENTS.md` (repo guidelines).
- Backend: Go service under `backend/`, currently exposes `/healthz` via `backend/cmd/api/main.go`; planned to use `sqlc` and `ogen` per design doc.
- Frontend: Flutter app planned under `app/` (not yet implemented).