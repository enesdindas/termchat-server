# termchat-server — Claude Context

## Build & Run

```bash
CGO_ENABLED=1 go build ./...          # Build check
CGO_ENABLED=1 go run ./cmd/server     # Run server
CGO_ENABLED=1 go test ./... -v        # Run all tests
make run                               # Alias for go run
make test                              # Alias for go test
```

**Important:** Always use `CGO_ENABLED=1` because `go-sqlite3` requires CGO.

## Architecture

```
cmd/server/main.go          Entry point: config → db → hub → router → listen
internal/config/            Env-var configuration
internal/db/                SQLite open + migration runner (embed migrations/*.sql)
internal/models/            Data access layer — all SQL queries live here
internal/auth/              JWT generation/validation + HTTP middleware
internal/hub/               WebSocket hub: fan-out by channel/DM subscriptions
internal/handlers/          HTTP handlers (thin: validate → call model → write JSON)
internal/router/            chi router assembly + middleware chain
```

## Key Design Decisions

- **SQLite with WAL mode**: Single file, WAL + synchronous=NORMAL for concurrent reads. `MaxOpenConns(1)` to serialize writes.
- **WebSocket auth**: JWT passed as `?token=` query param on upgrade (avoid header complexity with WS).
- **Hub fan-out**: `chanSubs[channelID][userID]` map — O(channel members) per broadcast.
- **Message ordering**: AUTOINCREMENT IDs as pagination cursors (not timestamps) — avoids clock skew.
- **Both WS and REST paths** for posting messages are supported (WS `message.send` is handled in hub; REST can call `models.CreateMessage` and then `hub.BroadcastChannelMessage`).

## Database Schema

Tables: `users`, `channels`, `channel_members`, `messages`, `direct_messages`, `schema_migrations`

Migrations live in `internal/db/migrations/` and are embedded via `//go:embed`.

## Testing

Tests live in `tests/` package. They spin up a real `httptest.Server` with an in-memory SQLite DB — no mocks. Add new tests in `tests/` using the helper functions in `helpers_test.go`.

## Environment Variables

| Var | Default |
|---|---|
| `SERVER_PORT` | `8080` |
| `DB_PATH` | `./termchat.db` |
| `JWT_SECRET` | `dev-secret-change-in-production` |
| `JWT_EXPIRY_HOURS` | `168` |
