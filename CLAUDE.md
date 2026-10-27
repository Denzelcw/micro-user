# CLAUDE.md

Guidance for Claude Code when working in this repository.

## Overview

`micro-user` is a Go microservices monorepo for user management, built as a learning/pet project.
It is a **Go workspace** (`go.work`, Go 1.27.1) with four modules:

| Module       | Path          | Role                                                         | Status                         |
|--------------|---------------|--------------------------------------------------------------|--------------------------------|
| `contracts`  | `contracts/`  | Protobuf definitions + generated Go code shared by services  | Active                         |
| `account`    | `account/`    | gRPC service: user profile CRUD (Postgres)                   | Working end-to-end             |
| `auth`       | `auth/`       | gRPC service: register/login, JWT access + refresh tokens    | Service/repo done, wiring WIP  |
| `gateway`    | `gateway/`    | Public HTTP API in front of `account` and `auth`             | Early scaffold (Goca-generated)|

Planned but not yet present: a `transaction` service (it already has a DB in `local-env/` and a slot in `contracts/Makefile`), and Kafka integration.

Code comments, READMEs and some logs are partly in Russian.

## Repository layout

```
.
├── go.work                    # workspace: account, auth, contracts, gateway
├── local-env/docker-compose.yaml  # Postgres x3 (account/auth/transaction) + Kafka + Kafka UI
├── contracts/                 # module "contracts"
│   ├── Makefile, Dockerfile   # protoc runs inside a Docker image
│   ├── account/*.proto  -> account/go/
│   ├── auth/*.proto     -> auth/go/
│   ├── gateway/*.proto  -> gateway/go/
│   └── pagination/*.proto -> pagination/go/
├── account/                   # module "account"
├── auth/                      # module "auth"
└── gateway/                   # module "gateway" (NOTE: has its own nested .git)
```

### Service layout (account & auth)

Both follow the same layered structure — keep new code consistent with it:

```
<svc>/
├── cmd/main.go                    # entry point: config.Load -> logger.New -> app.New(...).Run(ctx)
└── internal/
    ├── app/app.go                 # DI / wiring with lazy getters (getRepo -> getService -> getServer), gRPC server
    ├── config/config.go           # env config via caarlos0/env + godotenv (.env)
    ├── logger/logger.go           # zerolog console writer, dumps config on startup
    ├── server/server.go           # gRPC handlers; defines the service interface it depends on
    ├── service/service.go         # business logic; defines the Repository interface it depends on
    ├── repository/
    │   ├── repository.go          # GORM implementation
    │   ├── model/                 # GORM/DB structs (gorm column tags)
    │   └── mapper/                # domain <-> DB model
    ├── mapper/mapper.go           # protobuf <-> domain model
    ├── model/                     # domain models
    └── migrations/                # goose Go migrations, registered in init()
```

Conventions:
- **Interfaces are declared by the consumer** (`server` declares `AccountService`, `service` declares `Repository`).
- Three model layers: protobuf (`contracts/...`), domain (`internal/model`), DB (`internal/repository/model`). Convert only via the mappers.
- Logging: `*zerolog.Logger` passed in constructors; repositories log errors and wrap them with `fmt.Errorf("...: %w", err)`.
- Migrations are goose **Go** migrations (`goose.AddNamedMigrationContext`) imported in `main.go` via `_ "<svc>/internal/migrations"`, run at startup from `app.runMigrations`.
- gRPC servers embed `Unimplemented<Svc>Server` (account) — prefer that over `Unsafe...`.
- Generated protobuf packages are imported as `contracts/<name>/go` (e.g. `accountpb "contracts/account/go"`).

### Gateway

Generated with [Goca](https://github.com/sazardev/goca) (`.goca.yaml`), so its style differs from the other services:
- `cmd/server/main.go`: gorilla/mux HTTP server with `/health`, `/health/ready`, `/health/live`, Postgres via GORM.
- `pkg/config`, `pkg/logger`: Goca-style config (`PORT`, `DB_*`, `SERVER_*_TIMEOUT`, `JWT_*`).
- `internal/interceptor/jwt_interceptor.go`: JWT interceptor (in progress).
- `migrations/*.sql`: golang-migrate SQL migrations (not goose).
- Intended to expose `contracts/gateway/gateway_service.proto` (HTTP annotations via `google.api.http`) and call `account`/`auth` over gRPC.
- `gateway/go.mod` declares `go 1.21` while the workspace uses 1.27.1.
- `gateway/` contains its own `.git` directory — be careful with git operations; the outer repo sees it as untracked.

## Contracts / protobuf

- `account_service.proto` — `Account` service: `CreateUser`, `GetUser`, `GetUsers` (offset/limit pagination), `UpdateUser`, `DeleteUser`.
- `auth_service.proto` — `Auth` service: `Register`, `Login`, `Refresh`, `Validate`, `Logout`. Note the message is spelled `TokerPair` here; `auth_model.proto` defines a separate `TokenPair` used by the gateway.
- `gateway_service.proto` — public API combining auth + user endpoints.
- `pagination.proto` — `Pagination { offset, limit }`.

Regenerate Go code (requires Docker):

```bash
cd contracts && make gen     # builds proto-builder image, runs protoc for account, pagination, auth, gateway, transaction
cd contracts && make clean   # removes all generated */go dirs
```

Never hand-edit `*.pb.go` files; change the `.proto` and regenerate. When adding a new proto directory, add it to the loop in `contracts/Makefile`.

## Local environment

```bash
docker compose -f local-env/docker-compose.yaml up -d
```

| Service        | Host port | DB name       | Credentials       |
|----------------|-----------|---------------|-------------------|
| account PG     | 5432      | `account`     | postgres/postgres |
| auth PG        | 5433      | `auth`        | postgres/postgres |
| transaction PG | 5434      | `transaction` | postgres/postgres |
| Kafka          | 29092 (host), 9092 (docker net) | — | —      |
| Kafka UI       | 29093     | —             | —                 |

Each service reads `.env` from its own directory (`cp .env.example .env`). `.env` files are gitignored.

Env vars:
- **account**: `SERVICE_NAME`, `APP_ENV`, `HOST`, `PORT` (default 9000), `LOG_LEVEL`, `DB_DSN` (required).
  Example DSN: `postgres://postgres:postgres@localhost:5432/account?sslmode=disable`
- **auth**: `SERVICE_NAME`, `APP_ENV`, `GRPC_HOST`, `GRPC_PORT`, `LOG_LEVEL`, `DB_DSN`, `JWT_SECRET`, `ACCESS_TOKEN_TTL_MINUTES`, `REFRESH_TOKEN_TTL_DAYS`.
  Note: auth config uses `default:"..."` tags, which `caarlos0/env` ignores (it uses `envDefault`), so set every var explicitly.

## Build / run / test

Run commands from the module directory (the workspace resolves cross-module imports like `contracts/...`).

```bash
# account (has a full Makefile)
cd account
make build      # -> bin/account
make run        # clean + build + run
make test       # go test -v ./...
make lint       # golangci-lint
make fmt        # gofmt + gofumpt + goimports
make generate-mocks  # mockgen for internal/service/service.go

# auth (no Makefile yet)
cd auth && go build ./... && go test ./...

# gateway
cd gateway && make run   # go run cmd/server/main.go
```

Migrations run automatically on account startup (`goose.UpContext` with dir `internal/migrations`).

There are currently **no tests** in the repo.

## Known issues / WIP (check before assuming code works)

**auth**
- `cmd/main.go` is just `package cmd` — no `main`, service cannot start yet.
- `app.go` only has a constructor; fields are copy-pasted from account (`accountRepo`, `*service.AccountService`) and need renaming to auth types.
- `server.go` defines an empty `AccountService` interface and implements no RPCs.
- `service.New` does not set `cfg` → nil pointer on any JWT operation.
- Access token claims use `"sub"`, but `Validate` reads `"uid"` — validation will always fail.
- `Refresh` passes `rt.ID` (token row id) instead of `rt.UserID` to `issueTokens`; old refresh token is not revoked on refresh.
- `GetUserById` uses `Find` (never returns `ErrRecordNotFound`).
- Migration: `refresh_tokens.user_id` is `TEXT UNIQUE` referencing `users(id) BIGSERIAL` (type mismatch; UNIQUE allows only one session per user). Down migration drops `revoked_tokens` instead of `refresh_tokens`.

**account**
- Swagger/gin leftovers in `main.go` and `docs/` are unused by the gRPC server.
- Errors: repository returns `model.ErrUserNotFound` / `model.ErrUserAlreadyExists`; `server.toStatus` maps them to gRPC `NotFound` / `AlreadyExists` (everything else → `Internal`). Keep using these sentinels.

**gateway**
- Only health endpoints exist; no gRPC clients to account/auth yet. `jwt_interceptor.go` is mostly commented out.
- `contracts/gateway/go` is generated by `make gen` in Docker as root on first run — `chown` it back if needed.

When fixing any of these, regenerate contracts and keep changes scoped — the user is actively developing these pieces.

## Working guidelines

- Follow the existing layering (server → service → repository) and consumer-defined interfaces.
- Keep domain models free of GORM/protobuf tags.
- Add new DB changes as new goose migrations with timestamp names (`YYYYMMDDHHMMSS_name.go`); don't edit applied ones unless explicitly asked.
- Use `context.Context` as the first parameter and `db.WithContext(ctx)` in repositories.
- Run `go build ./...` and `go vet ./...` in each touched module before finishing.
