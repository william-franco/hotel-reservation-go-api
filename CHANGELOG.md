# Changelog

All notable changes to this project are documented in this file.

## 2026-12-13

- Commit: Added JSON.md examples, removed ARCH.md, and aligned README.
  - Removed `ARCH.md` and cross-workspace doc links; README documents layout and architecture.
  - Added `JSON.md` with sample request bodies for Postman and REST clients.

- Commit: Fixed Swagger generation after Clean Architecture migration.
  - Added missing `dto` import for address handler swag annotations.
  - Regenerated `docs/` so CI swagger drift check passes.

## 2026-12-12

- Commit: Renamed project to hotel-reservation-go-api.
  - Updated Go module path, imports, Swagger metadata and definition names, Docker/CI image and container names, and default SQLite filename to match the repository name.

- Commit: Restructure into Clean Architecture layers.
  - Removed feature-first layout; added `domain`, `ports`, `application` (including `dates.go`), `infrastructure`, and `internal/app/wire.go`; README and ARCH.md aligned.

## 2026-12-06

- Commit: Added Hotel Reservation Go API with rooms and date-range bookings.
  - Chi REST API with admin/client JWT, individual room catalog, client reservations with check-in/check-out overlap checks and nightly pricing; ViaCEP; SQLite; Swagger in development; Docker on port 8093; CI and smoke tests; English README.

## 2025-02-15

- Commit: Update project architecture.
  - Refined the project structure and responsibilities to improve maintainability and extensibility.

## 2025-02-16

- Commit: Initial commit.
  - Added project scaffold (README, gitignore, and tooling).

- Commit: Initial commit.
  - Added MIT LICENSE.