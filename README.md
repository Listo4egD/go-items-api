# go-items-api

Simple REST API for managing items, written in Go as a practice project
while switching from PHP.

Standard library only — no external dependencies.

## Features

- CRUD operations on items (in-memory store, thread-safe)
- Middleware chain: RequestID → Logger → Recovery → Timeout
- Request ID propagation (`X-Request-ID` header / context)
- Basic metrics endpoint (`/metrics`)
- Health check (`/healthz`)
- Graceful shutdown on `SIGINT` / `SIGTERM`
- JSON request/response, request body size limit, strict JSON decoding

## Requirements

- Go 1.27+

## Run

```bash
go run .
```

Server listens on `:8080` by default.

### Flags

| Flag | Default | Description |
|---|---|---|
| `-addr` | `:8080` | Listen address |
| `-shutdown-timeout` | `10s` | Graceful shutdown timeout |

## Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/healthz` | Health check |
| `GET` | `/metrics` | Basic metrics (requests, errors, panics, inflight) |
| `GET` | `/items?limit=N` | List items (default 10, max 1000) |
| `GET` | `/items/{id}` | Get item by ID |
| `POST` | `/items` | Create item, body: `{"name":"..."}` |
| `DELETE` | `/items/{id}` | Delete item |

### Example

```bash
curl -X POST localhost:8080/items -d '{"name":"book"}'
# {"id":"a1b2c3d4","name":"book","created_at":"2024-01-01T00:00:00Z"}

curl localhost:8080/items
curl localhost:8080/items/a1b2c3d4
curl -X DELETE localhost:8080/items/a1b2c3d4
```

## Limitations (intentional)

- In-memory storage — data is lost on restart
- No authentication / authorization
- No persistence, no pagination beyond `limit`
- No tests yet

## Project layout

```
main.go        — entry point, server lifecycle, graceful shutdown
handlers.go    — HTTP handlers, mux, JSON helper
middleware.go  — middleware chain, metrics, request ID
store.go       — in-memory thread-safe store
```
