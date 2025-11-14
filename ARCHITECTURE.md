# Panel System Backend Architecture

## Overview
This backend exposes a RESTful API for tracking aluminum panels from ordering through installation. It follows a clean layered architecture to keep HTTP, business logic, and persistence concerns isolated, while remaining pragmatic for a single Go service.

## Layered Layout
```
panel-system-backend/
├── cmd/server          # Program entrypoint (wire dependencies, start Gin)
├── internal
│   ├── api             # Router + middleware definitions
│   ├── handlers        # HTTP adapters (DTO validation + response mapping)
│   ├── services        # Business logic orchestrating repositories
│   ├── repository      # SQL queries & persistence models
│   ├── models          # Shared DTOs / request+response contracts
│   └── auth            # JWT utilities (sign/verify, claims)
├── pkg
│   ├── config          # Viper-based configuration loader
│   ├── database        # pgxpool initialization helpers
│   └── utils           # Hashing, response helpers, Excel parsing utils
└── db/migrations       # golang-migrate SQL files
```

Each handler depends only on its service; services depend on repositories and helper packages. Repositories receive a `*pgxpool.Pool` from `pkg/database` and never import Gin or request-specific types.

## Configuration & Bootstrapping
- `pkg/config`: Loads settings from `.env` (via Viper) and environment variables. Keys include `SERVER_PORT`, `DATABASE_URL`, `JWT_SECRET`, `TOKEN_TTL`, etc.
- `pkg/database`: Builds a pgxpool using the database URL and exposes `NewPool(ctx, cfg)` plus graceful shutdown helpers.
- `cmd/server/main.go`: Initializes config, logger, DB pool, repositories, services, router, and starts the HTTP server with proper shutdown handling.

## Authentication & Authorization
- `internal/auth/token.go` defines JWT claims (`user_id`, `org_id`, `role`) and helper functions to sign/verify tokens using `github.com/golang-jwt/jwt/v5`.
- `internal/api/middleware.go` hosts the auth middleware that validates the `Authorization: Bearer <token>` header, extracts claims, loads them into Gin context, and enforces role-based checks per route group.

## Request Flow
1. Gin routes defined in `internal/api/router.go` map to handlers grouped by feature (auth/projects/orders/panels/admin).
2. Handlers validate inputs using binding tags, leverage shared response helpers, and call the appropriate service.
3. Services implement domain logic such as permission checks, Excel import orchestration, shipment stats aggregation, or panel status transitions.
4. Repositories run SQL statements defined close to the code (using pgx), returning db models that services convert into API models.

## Database & Migrations
- SQL schema is captured verbatim in `db/migrations/000001_init_schema.up.sql` plus the down migration to drop all objects.
- Additional migrations (future) will append sequential files for new features.
- `make migrate-up` style command will run golang-migrate referencing the `DATABASE_URL` from config.

## Cross-Cutting Concerns
- **Error Handling**: Unified JSON response envelope `{ "success": bool, "data": any, "error": string }` with helper functions in `pkg/utils/response.go`.
- **Logging**: Use standard library `log` for now (can be swapped for zap later).
- **Excel Import**: `services.OrderService` orchestrates parsing via excelize and uses repositories to upsert panel types and bulk insert order items within a transaction.
- **Panel ID Generation**: `services.PanelService` (or supplier section of order service) generates sequential IDs using provided prefix and zero-padded counters, ensuring uniqueness via repository constraints.

## Testing Strategy
- Unit tests for services (mock repositories) cover role checks and state transitions.
- Integration tests can spin up a test database (future work) using the migrations.

This plan guides the upcoming implementation to ensure all business rules and APIs are covered systematically.
