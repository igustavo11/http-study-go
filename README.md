# http-request

A simple HTTP server in Go built with [chi](https://github.com/go-chi/chi) for learning purposes. Demonstrates routing, middleware, JSON handling, and in-memory CRUD.

## Stack

- **Go** — standard library + chi router
- **chi/v5** — lightweight HTTP router with middleware support

## Running

```bash
go run main.go
```

Server starts on `http://localhost:8080`.

## Endpoints

### Public

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/hours` | Returns the current server time |
| `GET` | `/users/{id}` | Returns a user by numeric ID |
| `POST` | `/users` | Creates a new user (JSON body, max 1000 bytes) |

### `/api` group

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `GET` | `/api/v1/users` | — | Placeholder v1 users list |
| `GET` | `/api/v2/users` | — | Placeholder v2 users list |
| `GET` | `/api/` | — | Root API route (uses RealIP middleware) |
| `GET` | `/api/healthcheck` | Basic Auth (`admin:admin`) | Health check endpoint |

## User model

```json
{
  "Username": "string",
  "id": "string (numeric)",
  "Role": "string"
}
```

> `Password` is never exposed in responses (`json:"-"`).

## Middleware

- **Recoverer** — catches panics and returns 500
- **RequestID** — attaches a unique ID to every request
- **Logger** — logs method, path, status, and duration
- **jsonMiddleware** — sets `Content-Type: application/json` on `/users` routes
- **BasicAuth** — protects `/api/healthcheck` with `admin:admin`
- **RealIP** — reads real client IP from headers on `/api/`

## In-memory database

Users are stored in a `map[int64]User`. The server starts with one seeded user:

```
ID: 1 | Username: admin | Role: admin
```

Data resets on every restart — this is intentional for a learning project.
