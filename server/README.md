
There are no other settings. Rooms and games live in memory; only accounts are
kept in a database, and there is no image storage. Shirt Showdown keeps drawings as stroke data in the room and
the browser draws them, so nothing needs a bucket or an image pipeline. The
largest frame a client may send is 256 KiB (`internal/ws`, `readLimit`), sized
for a full drawing.
# server

The session server. An HTTP service that speaks the wire protocol
(`../schema`) over WebSockets. No games yet — this is the plumbing: create/join
a room, watch players come and go, bounce an echo message.

## Run

```bash
go run ./cmd/server
```

Listens on `:8080` by default. WebSocket endpoint is `/ws`; `/healthz` returns
200.

### Configuration (env)

| Variable             | Default          | Meaning                                        |
| -------------------- | ---------------- | --------------------------------------------- |
| `PG_ADDR`            | `:8080`          | Listen address.                               |
| `PG_ALLOWED_ORIGINS` | `localhost:5173` | Comma-separated `Origin` patterns the browser may connect from. |
| `PG_DATABASE_URL`    | none             | Postgres address for accounts. Without it they are kept in memory and lost when the server stops. |
| `PG_COOKIE_SECURE`   | `true`           | Set to `false` to let the login cookie work over plain HTTP on a host other than `localhost`. Development only. |

### Database

Optional, and only for accounts. From the repository root, with Docker running:

```bash
docker compose up -d --wait
```

Then start the server with its address. In PowerShell:

```powershell
$env:PG_DATABASE_URL = "postgres://pg:pg@localhost:5434/party_games"
go run ./cmd/server
```

In bash, put `PG_DATABASE_URL=...` in front of `go run`. The server creates and
updates the tables itself when it starts, and refuses to start if it cannot reach
the database. `docker compose down` stops the database and keeps its data;
adding `-v` deletes the data too.

To look inside: `docker compose exec db psql -U pg party_games`.

**Changing the tables:** add a new numbered file to
`internal/postgres/migrations/`. Never edit one that has already run somewhere,
because it will not run again.

**Changing a query:** edit `internal/postgres/queries/`, then run `sqlc generate`
here. CI fails if the generated code is out of date. One-time setup:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
```

### Accounts

Logging in is optional; guests can do everything. These are plain HTTP, not
WebSocket messages, with bodies defined in `../schema/proto/core/auth.proto`:

| Endpoint            | Body        | Reply                                         |
| ------------------- | ----------- | --------------------------------------------- |
| `POST /auth/signup` | `SignUp`    | `CurrentAccount`, and sets the session cookie |
| `POST /auth/login`  | `LogIn`     | `CurrentAccount`, and sets the session cookie |
| `POST /auth/avatar` | `SetAvatar` | `CurrentAccount`                              |
| `POST /auth/logout` | none        | 204, and clears the cookie                    |
| `GET /auth/me`      | none        | `CurrentAccount`, empty for a guest           |

The web client must call them with `credentials: "include"`, because it is served
from another port. Failures are an `ErrorInfo`.

## Test

```bash
go test ./...            # all packages; skips the database tests unless told of one
go test -race ./...      # needs a C compiler (CGO); use this in CI
```

The database tests run when `PG_TEST_DATABASE_URL` is set, to the same address as
above for example. Each test makes its own database and drops it afterwards, so
yours is not touched. CI always runs them.

The race detector requires cgo and a C toolchain. On a machine without one
(`gcc: executable file not found`), run the plain `go test ./...` locally and
rely on CI for `-race`.

## Layout

```
cmd/server/         wiring and startup only
internal/ws/        WebSocket handling: read/write pumps, heartbeat
internal/auth/      accounts, passwords, login sessions, and the Store they are kept in
internal/postgres/  the accounts Store on Postgres: migrations, queries, and the code sqlc generates
internal/authhttp/  the /auth/ HTTP endpoints and the session cookie
internal/room/      room manager + per-room goroutine, join/leave lifecycle
internal/game/      Game interface + registry
internal/games/     one package per game: imposter, wavelength, fibblash, shirts, meltdown, friendprint, encore, wordworks, lastcall
internal/protocol/  generated wire types (do not edit; see ../schema)
```

### Design rules (see ../CLAUDE.md)

- One goroutine owns each room; every state change is a command on its channel.
  No locks on room state. The only lock is in `room.Manager`, guarding its map.
- Each connection has a read pump, a write pump, and a heartbeat goroutine.
  Outbound messages go through a buffered channel; if it fills, the connection
  is dropped rather than allowed to stall the room.
