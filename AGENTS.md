# AGENTS.md

## Project

Digital multiplayer implementation of Bohnanza, a bean-planting and trading card game.
Go API + SvelteKit frontend + Postgres + S3-compatible blob storage, run with Docker Compose.

## Stack

- Backend: Go 1.27, Gin, pgx/v5 (`database/sql`), Postgres 18, AWS SDK S3 (versitygw), HS256 JWT.
- Frontend: SvelteKit 3 / Svelte 5, TypeScript, Tailwind 4, static adapter. Mostly scaffold; API client is a stub in `frontend/src/services`. Style with Tailwind utility classes (Tailwind 4 is wired via `@tailwindcss/vite` and imported in `frontend/src/routes/layout.css`).
- Dev: Air reloads backend on :8080, Vite on :5173, Postgres on :5432, S3 on :7070.

## Layout

- `backend/cmd/api/main.go` wires config, stores, services, handlers, routes.
- `backend/internal/<domain>/` has `handler.go` (HTTP), `service.go` (rules, errors, interfaces), `store.go` (SQL). Domains: `bean`, `deck`, `gamevariant`, `game`, `gameevents`, plus `blobs`, `config`, `db`.
- `backend/migrations/` numbered up/down pairs. Schema: beans/payouts, decks, game_variants, games, players, games_players, fields, cards.
- `frontend/src/` routes, services, lib.
- `backend/storage/` is local S3 data; ignore it.

## Game Model

- Game states: `lobby`, `starting`, `started`.
- Card locations: `draw`, `discard`, `hand`, `field`, `redeemed`, `plant_trade`.
- Phases 1-5: plant first card, optional second plant, draw/trade/plant, trade, draw end of turn. Rules notes live in `backend/notes.md`.
- Cards are rows in `cards`; placement is tracked by `location`, `position`, `game_player_id`, `field_id`. Store mutations use transactions via `WithTx`.
- Create/join return a per-player JWT (`game_id` claim, `sub` = player id). Protected routes use `Authorization: Bearer`, verify `game_id` matches the path, and derive player id from claims.
- Services publish events to an in-memory broker; SSE at `GET /gameevents/:topic` (e.g. `game:12`). Events are not persisted and slow subscribers are dropped.
- `/admin/*` routes are currently unauthenticated; keep them out of public exposure.

## Commands

- Start stack: `docker compose up` / `make start`
- Apply migrations (required, not run automatically): `make migrate`
- Frontend check: `make check-frontend`; build: `make build-frontend`
- Backend tests: `cd backend && go test ./...` or `docker compose run --rm backend go test ./...`
- DB shell: `make enter-db`

## Conventions

- Don't write comments.
- Keep responses succinct.
- Keep handler -> service -> store separation; define narrow interfaces in the service and test with fakes.
- Map service errors to HTTP statuses in handlers.
- Schema changes need new numbered up and down migrations; never edit applied ones.
- New env vars go in `internal/config/config.go` and `.env.example`.
