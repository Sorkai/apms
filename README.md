# Aluminum Panel Management System (APMS)

Backend API for tracking aluminum panel orders from creation through installation. The service follows a layered Go architecture with Gin, PostgreSQL (pgx), and JWT auth.

## Tech Stack
- Go 1.21+
- Gin HTTP framework
- PostgreSQL 15+ with pgxpool
- JWT (github.com/golang-jwt/jwt/v5)
- Viper for config + `.env`
- golang-migrate SQL migrations
- Excelize for .xlsx parsing
- bcrypt for password hashing

## Project Layout
```
cmd/server             # main entrypoint
internal/api           # router + middleware
internal/handlers      # HTTP adapters
internal/services      # business logic
internal/repository    # pgx SQL access
internal/models        # DTOs
internal/auth          # JWT helpers
pkg/config             # Viper loader
pkg/database           # pgxpool factory
pkg/utils              # responses, hashing, excel helpers
db/migrations          # SQL schema files
```

## Getting Started
1. Copy the example env file and adjust values:
   ```bash
   cp .env.example .env
   ```
2. Ensure PostgreSQL is running and that the user in `DATABASE_URL` can create the APMS database.
3. Run migrations (requires [golang-migrate](https://github.com/golang-migrate/migrate)):
   ```bash
   migrate -database "$DATABASE_URL" -path db/migrations up
   ```
4. Start the API:
   ```bash
   go run ./cmd/server
   ```

The server listens on `SERVER_PORT` (default 8080).

## Testing
Run compilation tests across all packages:
```bash
go test ./...
```

## API Highlights
All endpoints live under `/api/v1` and return the envelope `{ "success": bool, "data"|"error": ... }`.

- `POST /auth/login` – username/password to JWT issuance.
- Client routes (require Client org): create/list projects, create orders, upload Excel order items, fetch order status.
- Supplier routes: list assigned orders, create shipments, bulk-generate panels with sequential IDs.
- Team routes: receive panels (sets `Received`), install panels (transition to `Installed`).
- Admin routes: create organizations and users (Admin-only).

Refer to `ARCHITECTURE.md` for deeper design notes.
