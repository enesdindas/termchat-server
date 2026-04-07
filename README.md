# termchat-server

Go backend for termchat — a terminal chat application. Provides REST and WebSocket APIs for channels, direct messages, and real-time delivery.

## Requirements

- Go 1.21+ with CGO enabled (for SQLite)
- `gcc` / clang (comes with Xcode Command Line Tools on macOS)

## Quick Start

```bash
# Run locally (creates termchat.db in current directory)
make run

# Or with custom config
SERVER_PORT=8080 DB_PATH=./data/chat.db JWT_SECRET=mysecret make run
```

## Docker

```bash
make docker-up    # Start server in Docker (port 8080)
make docker-down  # Stop
```

## Configuration

All configuration is via environment variables:

| Variable | Default | Description |
|---|---|---|
| `SERVER_PORT` | `8080` | HTTP listen port |
| `DB_PATH` | `./termchat.db` | SQLite database file path |
| `JWT_SECRET` | `dev-secret-change-in-production` | JWT signing secret |
| `JWT_EXPIRY_HOURS` | `168` | Token expiry in hours (7 days) |

## API

### Authentication
| Method | Path | Description |
|---|---|---|
| `POST` | `/auth/register` | Register: `{"username":"...","password":"..."}` |
| `POST` | `/auth/login` | Login → `{"data":{"token":"...","user":{...}}}` |

### Channels (require `Authorization: Bearer <token>`)
| Method | Path | Description |
|---|---|---|
| `GET` | `/api/channels` | List all channels |
| `POST` | `/api/channels` | Create channel: `{"name":"...","description":"..."}` |
| `GET` | `/api/channels/{id}` | Get channel details |
| `POST` | `/api/channels/{id}/join` | Join channel |
| `POST` | `/api/channels/{id}/leave` | Leave channel |
| `GET` | `/api/channels/{id}/members` | List channel members |
| `GET` | `/api/channels/{id}/messages` | Message history (`?before=<id>&limit=50`) |

### Direct Messages
| Method | Path | Description |
|---|---|---|
| `GET` | `/api/dm/{user_id}` | DM history with user (`?before=<id>&limit=50`) |

### Users
| Method | Path | Description |
|---|---|---|
| `GET` | `/api/me` | Current user profile |
| `GET` | `/api/users` | List all users |
| `GET` | `/api/users/{id}` | Get user by ID |

### WebSocket
Connect: `ws://localhost:8080/ws?token=<JWT>`

Messages use a JSON envelope: `{"type":"<event>","payload":{...}}`

**Client → Server:**
- `subscribe` — `{"channel_ids":[1,2],"dm_user_ids":[3]}`
- `message.send` — `{"channel_id":1,"content":"Hello"}`
- `dm.send` — `{"recipient_id":3,"content":"Hey"}`
- `typing.start` / `typing.stop` — `{"channel_id":1}`

**Server → Client:**
- `message.new` — new channel message
- `dm.new` — new direct message
- `typing.indicator` — typing status

## Development

```bash
make test    # Run all tests
make lint    # Run go vet
make clean   # Remove build artifacts
```
