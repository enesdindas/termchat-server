# termchat-server

Go backend for termchat — a terminal chat application. Provides REST and WebSocket APIs for channels, direct messages, and real-time delivery.

**Looking to use termchat?** Install the client: [enesdindas/termchat-client](https://github.com/enesdindas/termchat-client)

## Self-hosting

### Docker (recommended)

```bash
docker build -t termchat-server .
docker run -p 8080:8080 \
  -e JWT_SECRET=change-this-secret \
  -e DB_PATH=/data/termchat.db \
  -v $(pwd)/data:/data \
  termchat-server
```

### From source

Requires Go 1.21+ with CGO enabled (needs `gcc`).

```bash
git clone https://github.com/enesdindas/termchat-server
cd termchat-server
make run
```

Point the client at your server:

```bash
TERMCHAT_SERVER=http://your-server:8080 termchat
```

### Deploy to Render (free)

1. Fork this repo
2. Go to [dashboard.render.com](https://dashboard.render.com) → New → Blueprint
3. Connect your fork — `render.yaml` is already configured
4. Click Apply

Render will build the Docker image and deploy automatically. `JWT_SECRET` is auto-generated.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `SERVER_PORT` | `8080` | HTTP listen port (Render sets `PORT` automatically) |
| `DB_PATH` | `./termchat.db` | SQLite database file path |
| `JWT_SECRET` | `dev-secret-change-in-production` | JWT signing secret — **change this in production** |
| `JWT_EXPIRY_HOURS` | `168` | Token expiry in hours (7 days) |

## API

### Authentication

| Method | Path | Body | Description |
|---|---|---|---|
| `POST` | `/auth/register` | `{"username":"...","password":"..."}` | Create account |
| `POST` | `/auth/login` | `{"username":"...","password":"..."}` | Login → returns JWT |

### Channels

All endpoints require `Authorization: Bearer <token>`.

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/channels` | List all channels |
| `POST` | `/api/channels` | Create channel: `{"name":"...","description":"...","is_private":false}` |
| `GET` | `/api/channels/{id}` | Get channel details |
| `POST` | `/api/channels/{id}/join` | Self-join (public channels only — private returns 403) |
| `POST` | `/api/channels/{id}/leave` | Self-leave |
| `GET` | `/api/channels/{id}/members` | List channel members |
| `POST` | `/api/channels/{id}/members` | Owner adds a user: `{"user_id":42}` |
| `DELETE` | `/api/channels/{id}/members/{userID}` | Owner removes a user (or user removes themselves) |
| `GET` | `/api/channels/{id}/messages` | Message history (`?before=<id>&limit=50`) |

### Channel privacy

Channels are public by default. Set `"is_private": true` when creating a channel to restrict it:

- **Public channels** — any authenticated user may self-join via `POST /api/channels/{id}/join`.
- **Private channels** — `POST /api/channels/{id}/join` returns `403 FORBIDDEN`. Only the channel owner can add members via `POST /api/channels/{id}/members`. The owner cannot be removed.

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

Connect: `ws://<host>/ws?token=<JWT>`

Messages use a JSON envelope: `{"type":"<event>","payload":{...}}`

**Client → Server:**

| Event | Payload |
|---|---|
| `subscribe` | `{"channel_ids":[1,2],"dm_user_ids":[3]}` |
| `message.send` | `{"channel_id":1,"content":"Hello"}` |
| `dm.send` | `{"recipient_id":3,"content":"Hey"}` |
| `typing.start` / `typing.stop` | `{"channel_id":1}` |

**Server → Client:**

| Event | Description |
|---|---|
| `message.new` | New channel message |
| `dm.new` | New direct message |
| `typing.indicator` | Typing status update |

## Development

```bash
make test    # Run all tests (requires CGO_ENABLED=1)
make lint    # Run go vet
make build   # Compile binary to bin/
make clean   # Remove build artifacts
```
