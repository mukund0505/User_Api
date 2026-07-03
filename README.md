# user-api

A production-style **User module** for a Go + Chi + MongoDB backend, built as a
template/blueprint for an e-commerce platform (product, cart, order, wishlist,
review, etc. will follow the same pattern).

## Architecture

```
HTTP Request
     │
     ▼
  Router (Chi)
     │
     ▼
Middleware (RequestID → Recovery → Logger → [Auth on protected routes])
     │
     ▼
  Handler        — knows HTTP only: decode JSON, validate shape, call service
     │
     ▼
  Service        — business rules: duplicate checks, hashing, JWT issuing
     │
     ▼
 Repository      — MongoDB only: Find/Insert/Update/Delete/Aggregate
     │
     ▼
   MongoDB
```

Each layer only knows about the layer directly below it. The repository
doesn't know HTTP exists; the handler doesn't know Mongo exists. Swap Mongo
for Postgres later and only `repository.go` changes.

## Project layout

```
user-api/
├── cmd/server/main.go          # composition root: wires repo→service→handler, starts http server
├── internal/
│   ├── config/                 # env var loading, shared by every future module
│   ├── database/                # mongo connection, shared
│   ├── middleware/              # request id, logger, recovery, jwt auth — shared
│   ├── response/                 # consistent JSON envelope for success/error — shared
│   ├── validator/                # struct-tag validation wrapper — shared
│   ├── routes/                   # central route registration; future modules plug in here
│   └── user/                     # <-- the feature module itself
│       ├── model.go              #     MongoDB document shape
│       ├── dto.go                #     request/response shapes (never expose model directly)
│       ├── errors.go             #     sentinel domain errors
│       ├── repository.go         #     CRUD + aggregations
│       ├── service.go            #     business logic (register, login, etc.)
│       └── handler.go            #     HTTP layer, maps errors -> status codes
└── pkg/
    ├── jwtutil/                  # token generation/parsing, reused by any protected module
    └── hashutil/                 # bcrypt wrapper
```

When you add `product/`, `cart/`, `order/` modules, each becomes a folder
under `internal/` with the exact same five files (`model.go`, `dto.go`,
`errors.go`, `repository.go`, `service.go`, `handler.go`), and you register
its routes in `internal/routes/routes.go` the same way `registerUserRoutes`
is registered. `cmd/server/main.go` wires it up the same way too — that's
the repeatable part of this exercise.

## Setup

```bash
cp .env.example .env          # edit JWT_SECRET, MONGO_URI as needed
go mod tidy
go run ./cmd/server
```

Requires a running MongoDB instance (`docker run -d -p 27017:27017 mongo` is
the fastest way to get one locally).

## Endpoints

| Method | Path                          | Auth | Description                  |
|--------|-------------------------------|------|-------------------------------|
| GET    | /health                       | no   | liveness check                |
| POST   | /api/v1/users/register        | no   | create account                |
| POST   | /api/v1/users/login           | no   | returns JWT access token      |
| GET    | /api/v1/users/me              | yes  | current authenticated user    |
| GET    | /api/v1/users/{id}            | yes  | get user by id                |
| GET    | /api/v1/users/                | yes  | list users (paginated)        |
| PATCH  | /api/v1/users/{id}            | yes  | update user                   |
| DELETE | /api/v1/users/{id}            | yes  | delete user                   |
| GET    | /api/v1/users/stats/by-role   | yes  | aggregation: count by role    |
| GET    | /api/v1/users/stats/signup-trend?days=30 | yes | aggregation: daily signups |

All responses use a consistent envelope:

```json
{ "success": true, "data": { ... } }
{ "success": false, "error": { "code": "EMAIL_EXISTS", "message": "...", "details": null } }
```

## Example requests

```bash
# Register
curl -X POST localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Mukund","email":"mukund@gmail.com","password":"secret123"}'

# Login
curl -X POST localhost:8080/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{"email":"mukund@gmail.com","password":"secret123"}'

# Authenticated request
curl localhost:8080/api/v1/users/me -H "Authorization: Bearer <token>"
```

## Why each piece exists (quick reference)

- **DTOs separate from models** — the Mongo document (with `password` hash)
  must never leak into an HTTP response. `dto.go` is the only thing the
  handler ever sends back.
- **Sentinel errors in `errors.go`** — the service returns plain Go errors
  (`ErrEmailAlreadyExists`, `ErrUserNotFound`, ...) with zero HTTP knowledge.
  Only `handler.go`'s `handleError` maps them to status codes. This keeps
  the service layer reusable outside HTTP (e.g. a future CLI or gRPC layer).
- **Middleware order matters**: RequestID first (so logger/recovery can use
  it), then Recovery (so a panic anywhere downstream is still caught and
  logged with a request id), then Logger, then per-route Auth.
- **Repository indexes**: `EnsureIndexes` creates a unique index on `email`
  at startup — the database is the final guarantee against race-condition
  duplicate registrations, not just the service-layer check.
- **Aggregation examples**: `CountByRole` and `SignupsLastNDays` show the
  `mongo.Pipeline{...}` pattern you'll reuse for things like "revenue by
  category" or "orders per day" in the product/order modules.

## Next steps (applying this to e-commerce)

1. Copy `internal/user/` as a template → `internal/product/`, rename the
   five files' contents to product fields/rules.
2. Add `registerProductRoutes` in `routes.go`.
3. Wire `product.NewRepository/NewService/NewHandler` in `main.go`, same
   three lines as the user module.
4. Repeat for cart, order, wishlist, review — each module's service layer
   can call into other modules' services directly (e.g. Cart service calls
   Product service to validate stock) without ever touching their handlers
   or repositories.
