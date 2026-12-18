# MyriS backend

`myris-api` is the server component of MyriS: a small JSON API written in Go, with its data in
SQLite. It builds into one static binary that needs no runtime, C libraries or database server.

> **Status:** skeleton. The health check works. Device and administration endpoints are not
> implemented yet, so every request to them is denied.

## Layout

| Path | Contents |
|---|---|
| `cmd/myris-api/` | `main`: configuration, logging, database, listener, graceful shutdown |
| `internal/config/` | Reads and validates the environment |
| `internal/httpapi/` | Router, middleware, JSON helpers, error codes |
| `internal/store/` | Opens SQLite and applies the schema migrations |
| `internal/store/migrations/` | Migrations, `NNNN_name.sql`, embedded in the binary |

## Configuration

Configuration comes from the environment only: there are no configuration files or flags.
Invalid values stop the service at startup with a message that names the variable (exit
status 2). [`.env.example`](.env.example) lists the variables.

| Variable | Required | Default | Meaning |
|---|---|---|---|
| `MYRIS_LISTEN` | no | `127.0.0.1:8090` | `unix:/absolute/path` for a unix socket, or a loopback address: `127.0.0.1:PORT` or `[::1]:PORT`. Any other address is refused. |
| `MYRIS_DB` | yes | | Absolute path of the SQLite database file. Created with mode `0600` if missing; the directory must exist. |
| `MYRIS_LOG_LEVEL` | no | `info` | `debug`, `info`, `warn` or `error` |

An empty variable counts as unset.

## API

All paths are under `/myris/api/`.

| Method | Path | Authentication | Response |
|---|---|---|---|
| `GET` | `/myris/api/v1/health` | none | `200 {"status":"ok","version":"…"}`, or `503 unavailable` if the database does not answer within 1 s |
| any | every other path under `/myris/api/v1/` | device session (not implemented) | `401 auth_required` |
| any | every path under `/myris/api/root/v1/` | administration session (not implemented) | `401 auth_required` |
| any | anything else | | `404 not_found` |

A known path with the wrong method gets `405 method_not_allowed` and an `Allow` header.

Responses are JSON and carry `Cache-Control: no-store`, `X-Content-Type-Options: nosniff` and
an `X-Request-Id` header. Errors have one shape:

```json
{"error":"not_found","request_id":"3f2a…"}
```

The `error` value is a stable code that clients map to their own translated text. Responses
never carry error messages or stack traces.

| Status | Codes |
|---|---|
| 400 | `bad_request` |
| 401 | `auth_required`, `token_expired`, `device_revoked` |
| 403 | `activation_failed`, `forbidden`, `fresh_auth_required` |
| 404 | `not_found` |
| 405 | `method_not_allowed` |
| 413 | `too_large` |
| 429 | `rate_limited`, `quota_exceeded` |
| 500 | `internal` |
| 503 | `unavailable`, `maintenance`, `ai_unavailable` |

## Run locally

You need Go 1.26 or newer. The `go` command downloads the exact toolchain that `go.mod` asks
for.

```bash
cd backend
MYRIS_DB="$PWD/local.db" go run ./cmd/myris-api
```

In another terminal:

```bash
curl -i http://127.0.0.1:8090/myris/api/v1/health
```

On a unix socket:

```bash
MYRIS_LISTEN="unix:$PWD/myris-api.sock" MYRIS_DB="$PWD/local.db" go run ./cmd/myris-api
curl -i --unix-socket myris-api.sock http://localhost/myris/api/v1/health
```

Stop the service with Ctrl+C or `SIGTERM`. It stops accepting connections, gives running
requests up to 10 seconds to finish, and removes its socket.

## Test

```bash
cd backend
gofmt -l .
go vet ./...
go test -race -count=1 ./...
```

`-race` needs a C compiler; without one, run `go test -count=1 ./...`. CI also runs
[govulncheck](https://go.dev/doc/security/vuln/) and checks that `go.mod` and `go.sum` are tidy.

## Build for arm64

The SQLite driver is pure Go, so cross-compiling needs no C toolchain:

```bash
cd backend
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath \
  -ldflags "-s -w -X main.version=$(git rev-parse --short HEAD)" \
  -o dist/myris-api-linux-arm64 ./cmd/myris-api
```

Use `GOARCH=amd64` for x86-64. CI builds both and keeps the arm64 binary as an artifact for
14 days.

## Database and migrations

- SQLite runs in WAL mode with `busy_timeout` 5000 ms, foreign keys on and `synchronous=NORMAL`.
  Read-write transactions start with `BEGIN IMMEDIATE`, so they never fail halfway with "database
  is locked".
- Migrations live in `internal/store/migrations/` as `NNNN_name.sql`, numbered from `0001`
  without gaps. At startup the pending ones run in order, each in its own transaction, and are
  recorded in `schema_migrations`.
- Never edit a migration after it has been released; add a new one.
- If the database has a newer schema than the binary knows, for example after a rollback, the
  service refuses to start. Deploy the newer binary or restore a backup.

## Security notes

- **Never on a public interface.** The service listens only on a unix socket or on
  `127.0.0.1` / `[::1]`. Public traffic reaches it through a reverse proxy or tunnel on the same
  host. A unix socket is created with mode `0660`; a stale socket is replaced, any other file
  is left alone.
- **Deny by default.** Device and administration routes sit behind separate authentication
  middleware that denies every request until sessions are implemented. Authentication runs
  before routing, so clients without a session cannot discover which routes exist. Paths that
  are not in canonical form (`..`, `//`, a trailing `/`, encoded slashes) get `404` instead of
  being cleaned or redirected.
- **No IP addresses in logs.** The access log is JSON with exactly these fields: time, method,
  route pattern (never the raw path), status, duration and request ID. Client IP addresses,
  headers, query strings, request bodies and tokens are never logged. Request IDs are random
  and generated by the server; IDs sent by clients are ignored.
- **Small inputs.** Request bodies are limited to 4 KiB (16 KiB for routes that need more),
  headers to 16 KiB. JSON is decoded strictly: one value, no unknown fields.
- **Timeouts.** 5 s to read headers, 15 s to read a request, 30 s to write a response, 60 s
  for idle connections.
- **Private files.** The database file is created with mode `0600`.
