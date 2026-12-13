<div align="center">

<img src="https://skillicons.dev/icons?i=go,nextjs,ts&theme=dark" alt="Go, Next.js, TypeScript" height="64" />

# Go + gRPC + Next.js Monorepo

**A production-ready Turborepo template.** It combines a modular Go gRPC API, a Next.js 16 web app, a shared shadcn/ui design system and type-safe protobuf contracts used by both.

Clone it, run three commands, and start writing features.

<p>
  <img alt="Go" src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go&logoColor=white" />
  <img alt="gRPC" src="https://img.shields.io/badge/gRPC-ConnectRPC-244C5A?style=for-the-badge&logo=grpc&logoColor=white" />
  <img alt="Next.js" src="https://img.shields.io/badge/Next.js-16-000000?style=for-the-badge&logo=nextdotjs&logoColor=white" />
  <img alt="React" src="https://img.shields.io/badge/React-19-61DAFB?style=for-the-badge&logo=react&logoColor=black" />
  <img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-5-3178C6?style=for-the-badge&logo=typescript&logoColor=white" />
</p>
<p>
  <img alt="Turborepo" src="https://img.shields.io/badge/Turborepo-2-EF4444?style=for-the-badge&logo=turborepo&logoColor=white" />
  <img alt="pnpm" src="https://img.shields.io/badge/pnpm-workspaces-F69220?style=for-the-badge&logo=pnpm&logoColor=white" />
  <img alt="shadcn/ui" src="https://img.shields.io/badge/shadcn%2Fui-63%20components-000000?style=for-the-badge&logo=shadcnui&logoColor=white" />
  <img alt="Tailwind CSS" src="https://img.shields.io/badge/Tailwind-v4-06B6D4?style=for-the-badge&logo=tailwindcss&logoColor=white" />
  <img alt="Buf" src="https://img.shields.io/badge/Buf-protobuf-0E5DF5?style=for-the-badge&logo=buf&logoColor=white" />
</p>
<p>
  <img alt="PostgreSQL" src="https://img.shields.io/badge/PostgreSQL-17-4169E1?style=for-the-badge&logo=postgresql&logoColor=white" />
  <img alt="Redis" src="https://img.shields.io/badge/Redis-7-DC382D?style=for-the-badge&logo=redis&logoColor=white" />
  <img alt="Docker" src="https://img.shields.io/badge/Docker-Compose-2496ED?style=for-the-badge&logo=docker&logoColor=white" />
  <img alt="GitHub Actions" src="https://img.shields.io/badge/CI-GitHub%20Actions-2088FF?style=for-the-badge&logo=githubactions&logoColor=white" />
  <img alt="Zod" src="https://img.shields.io/badge/Zod-4-3E67B1?style=for-the-badge&logo=zod&logoColor=white" />
</p>

<img src="https://skillicons.dev/icons?i=go,nextjs,react,ts,tailwind,postgres,redis,docker,githubactions,pnpm&perline=10" alt="Tech stack" />

</div>

---

## 📚 Table of contents

1. [✨ Features](#-features)
2. [🧰 Tech stack](#-tech-stack)
3. [📁 Project structure](#-project-structure)
4. [🚀 Quick start](#-quick-start)
5. [📜 Scripts](#-scripts)
6. [🔐 Environment variables](#-environment-variables)
7. [🏗️ Architecture](#️-architecture)
8. [📦 Packages guide](#-packages-guide)
   - [apps/api: Go gRPC API](#appsapi-go-grpc-api)
   - [apps/web: Next.js app](#appsweb-nextjs-app)
   - [packages/proto: protobuf contracts](#packagesproto-protobuf-contracts)
   - [packages/ui: shadcn/ui design system](#packagesui-shadcnui-design-system)
   - [packages/eslint-config and packages/typescript-config](#packageseslint-config-and-packagestypescript-config)
9. [🛠️ Utilities reference](#️-utilities-reference)
10. [➕ Adding a feature](#-adding-a-feature-step-by-step)
11. [🧹 Removing the demo feature](#-removing-the-demo-feature)
12. [🐳 Docker and production](#-docker-and-production)
13. [📈 Scaling to microservices](#-scaling-to-microservices)
14. [🤖 CI/CD](#-cicd)
15. [🩺 Troubleshooting](#-troubleshooting)

---

## ✨ Features

|     | Feature                                 | Details                                                                                                                                                                                       |
| --- | --------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 🔗  | **One contract, two languages**         | `.proto` files generate Go server code and TypeScript client code with Buf. The generators are pinned, so nothing has to be installed globally.                                               |
| 🔌  | **One port, every protocol**            | The API serves gRPC, gRPC-Web and Connect (HTTP/JSON) on `:8080`, plus gRPC health checks, server reflection and `/healthz` and `/readyz` probes.                                             |
| 🧱  | **Strictly layered modules**            | Every feature is a vertical slice: `model` → `schema` → `repository` → `service` → `controller` → `routes`.                                                                                   |
| 🛡️  | **Validated configuration**             | All env vars are validated at boot: Go uses `caarlos0/env` and `validator`, the web app uses Zod. Bad config fails fast with a readable list.                                                 |
| 🧾  | **Shared error and response contracts** | `ApiError`, `ApiResponse`, `asyncHandler` and `validate` on the web mirror `apperror`, `response`, `handler` and `validator` in Go. Both use the same error codes and the same JSON envelope. |
| ⚡  | **Fast search at scale**                | Postgres `pg_trgm` GIN indexes, Redis cache-aside, and a tuned pgx pool.                                                                                                                      |
| 🎨  | **Full design system**                  | All 63 shadcn/ui components live in a shared `@workspace/ui` package, with light and dark themes. Any shadcn-compatible registry works.                                                       |
| 🐳  | **Production images**                   | A distroless API image of about 43 MB and a standalone Next.js image, both running as non-root users.                                                                                         |
| 🧩  | **Microservice-ready**                  | Choose which modules a process serves with `ENABLED_MODULES`, and scale each domain independently.                                                                                            |
| 🚫  | **No `src` folders**                    | Flat, predictable paths everywhere.                                                                                                                                                           |

## 🧰 Tech stack

| Layer                                                                      | Technology                                                                                       |
| -------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| <img src="https://skillicons.dev/icons?i=go" height="20" /> **API**        | Go 1.25, ConnectRPC (gRPC compatible), pgx v5, goose, go-redis v9, slog, go-playground/validator |
| <img src="https://skillicons.dev/icons?i=nextjs" height="20" /> **Web**    | Next.js 16 (App Router, Turbopack), React 19, TanStack Query 5, Zod 4                            |
| <img src="https://skillicons.dev/icons?i=tailwind" height="20" /> **UI**   | shadcn/ui, Radix UI, Tailwind CSS v4, lucide-react, next-themes, sonner                          |
| 🔗 **Contracts**                                                           | Protocol Buffers, Buf, protoc-gen-go, protoc-gen-connect-go, protoc-gen-es                       |
| <img src="https://skillicons.dev/icons?i=postgres" height="20" /> **Data** | PostgreSQL 17, Redis 7                                                                           |
| <img src="https://skillicons.dev/icons?i=docker" height="20" /> **Ops**    | Docker Compose, multi-stage Dockerfiles, GitHub Actions, Dependabot                              |
| <img src="https://skillicons.dev/icons?i=pnpm" height="20" /> **Monorepo** | Turborepo 2, pnpm workspaces, Go workspaces (`go.work`)                                          |

## 📁 Project structure

```text
.
├── apps/
│   ├── api/                              Go gRPC API
│   │   ├── cmd/server/main.go            Entry point (signals and exit codes)
│   │   ├── internal/
│   │   │   ├── app/                      Composition root and module registry
│   │   │   ├── cache/                    Redis client and Remember[T] cache-aside
│   │   │   ├── config/                   Validated environment configuration
│   │   │   ├── database/                 pgx pool and embedded goose migrations
│   │   │   ├── modules/                  Module contract and router
│   │   │   │   └── user/                 Demo feature (complete vertical slice)
│   │   │   └── server/                   HTTP/2 server, health, reflection, CORS
│   │   ├── pkg/                          Reusable, app-agnostic utilities
│   │   │   ├── apperror/                 Typed errors mapped to gRPC and HTTP codes
│   │   │   ├── handler/                  Error-returning HTTP handler wrapper
│   │   │   ├── interceptor/              Recovery, logging, error and timeout interceptors
│   │   │   ├── logger/                   slog setup (text or JSON)
│   │   │   ├── pagination/               Page params and page info
│   │   │   ├── response/                 JSON response envelope
│   │   │   └── validator/                Struct validation with field errors
│   │   ├── .env.example
│   │   └── Dockerfile
│   └── web/                              Next.js app
│       ├── app/                          Pages, layouts, API route handlers (BFF)
│       │   └── api/                      /api/health, /api/users/search, /api/users/[id]
│       ├── components/                   Providers, header, theme toggle
│       ├── config/site.ts                Branding and links
│       ├── features/
│       │   └── users/                    Demo feature (api, components, hooks, schemas, server, types)
│       ├── hooks/                        Shared hooks (useDebounce)
│       ├── lib/
│       │   ├── api/                      ApiError, ApiResponse, asyncHandler, validate, httpClient
│       │   ├── env/                      Zod-validated server and client env
│       │   └── grpc/                     Shared gRPC transport and client factory
│       ├── .env.example
│       └── Dockerfile
├── packages/
│   ├── proto/                            Protobuf definitions and generated Go and TS code
│   │   ├── definitions/                  *.proto source files
│   │   └── gen/{go,ts}/                  Generated code (committed)
│   ├── ui/                               shadcn/ui components, hooks, lib, styles
│   ├── eslint-config/                    Shared ESLint flat configs
│   └── typescript-config/                Shared tsconfig presets
├── scripts/setup.mjs                     Creates local .env files from the examples
├── .github/                              CI workflow, Dependabot, PR and issue templates
├── docker-compose.yml                    Postgres and Redis (plus the optional full stack)
├── go.work                               Go workspace (api + proto)
├── pnpm-workspace.yaml
└── turbo.json                            Task pipeline
```

## 🚀 Quick start

### Prerequisites

| Tool                                                                    | Version                               | Check         |
| ----------------------------------------------------------------------- | ------------------------------------- | ------------- |
| <img src="https://skillicons.dev/icons?i=nodejs" height="16" /> Node.js | 20.9+ (24 recommended, see `.nvmrc`)  | `node -v`     |
| <img src="https://skillicons.dev/icons?i=pnpm" height="16" /> pnpm      | 10+                                   | `pnpm -v`     |
| <img src="https://skillicons.dev/icons?i=go" height="16" /> Go          | 1.25+                                 | `go version`  |
| <img src="https://skillicons.dev/icons?i=docker" height="16" /> Docker  | Docker Desktop or Engine with Compose | `docker info` |

### Run it

```bash
pnpm install      # 1. install JS dependencies (Go modules download on first run)
pnpm env:init     # 2. create .env, apps/api/.env and apps/web/.env.local
pnpm docker:up    # 3. start Postgres and Redis
pnpm dev          # 4. start the API on :8080 and the web app on :3000
```

Open **http://localhost:3000** and search for `alex`, `engineer` or `designer`.

On first boot the API applies the migrations and seeds five demo users:

| Name            | Email                       | Role              |
| --------------- | --------------------------- | ----------------- |
| Alex Johnson    | alex.johnson@example.com    | Software Engineer |
| Priya Sharma    | priya.sharma@example.com    | Product Manager   |
| Marcus Chen     | marcus.chen@example.com     | DevOps Engineer   |
| Sofia Rodriguez | sofia.rodriguez@example.com | UI/UX Designer    |
| Ethan Williams  | ethan.williams@example.com  | Data Scientist    |

### Talk to the API directly

```bash
# Connect protocol (plain HTTP + JSON)
curl -X POST http://localhost:8080/user.v1.UserService/SearchUsers \
  -H "Content-Type: application/json" \
  -d '{"query":"engineer","pagination":{"page":1,"pageSize":10}}'

# Native gRPC with grpcurl (reflection is enabled)
grpcurl -plaintext localhost:8080 list
grpcurl -plaintext -d '{"query":"alex"}' localhost:8080 user.v1.UserService/SearchUsers

# Probes
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

## 📜 Scripts

Run these from the repository root.

| Command                               | What it does                                                                  |
| ------------------------------------- | ----------------------------------------------------------------------------- |
| `pnpm dev`                            | Run the API and web app in watch mode                                         |
| `pnpm dev:api` / `pnpm dev:web`       | Run only one app                                                              |
| `pnpm build`                          | Build everything (Go binary at `apps/api/bin/api`, Next.js standalone output) |
| `pnpm start`                          | Build, then start every app in production mode                                |
| `pnpm lint`                           | ESLint, `go vet` and `buf lint`                                               |
| `pnpm typecheck`                      | TypeScript (`next typegen` + `tsc`) and Go compile checks                     |
| `pnpm format`                         | Prettier, `gofmt` and `buf format`                                            |
| `pnpm format:check`                   | Check formatting without writing                                              |
| `pnpm generate`                       | Regenerate Go and TypeScript code from the `.proto` files                     |
| `pnpm ui:add <name>`                  | Add a shadcn component or registry item to `packages/ui`                      |
| `pnpm env:init`                       | Create local env files from the examples (never overwrites)                   |
| `pnpm docker:up` / `pnpm docker:down` | Start or stop Postgres and Redis                                              |
| `pnpm docker:logs`                    | Follow container logs                                                         |
| `pnpm docker:app`                     | Build and run the whole stack (Postgres, Redis, API, web) in Docker           |

Filter any Turborepo task to one package, for example `pnpm turbo build --filter=api`.

## 🔐 Environment variables

Every variable is validated on startup. Each `.env.example` is the source of truth, and `pnpm env:init` copies them for you.

<details open>
<summary><b><img src="https://skillicons.dev/icons?i=go" height="14" /> API: <code>apps/api/.env</code></b></summary>

| Variable                                                         | Default                 | Rule                                       | Description                                  |
| ---------------------------------------------------------------- | ----------------------- | ------------------------------------------ | -------------------------------------------- |
| `APP_NAME`                                                       | `api`                   | required                                   | Service name used in logs and probes         |
| `APP_ENV`                                                        | `development`           | `development` \| `staging` \| `production` | Runtime environment                          |
| `LOG_LEVEL`                                                      | `info`                  | `debug` \| `info` \| `warn` \| `error`     | Minimum log level                            |
| `LOG_FORMAT`                                                     | `text`                  | `text` \| `json`                           | Use `json` in production                     |
| `HTTP_HOST`                                                      | `0.0.0.0`               | required                                   | Bind address                                 |
| `HTTP_PORT`                                                      | `8080`                  | 1 to 65535                                 | Port for every protocol                      |
| `HTTP_READ_TIMEOUT` / `HTTP_WRITE_TIMEOUT` / `HTTP_IDLE_TIMEOUT` | `15s` / `30s` / `120s`  | > 0                                        | Server timeouts                              |
| `HTTP_SHUTDOWN_TIMEOUT`                                          | `20s`                   | > 0                                        | Graceful drain window                        |
| `HTTP_REQUEST_TIMEOUT`                                           | `10s`                   | > 0                                        | Default deadline for every RPC               |
| `CORS_ALLOWED_ORIGINS`                                           | `http://localhost:3000` | 1 or more                                  | Comma-separated origins                      |
| `GRPC_REFLECTION`                                                | `true`                  | bool                                       | Enable gRPC reflection                       |
| `DATABASE_URL`                                                   | none                    | **required**, URL                          | Postgres connection string                   |
| `DATABASE_MAX_CONNS` / `DATABASE_MIN_CONNS`                      | `25` / `2`              | min ≤ max                                  | Pool size                                    |
| `DATABASE_MAX_CONN_LIFETIME` / `DATABASE_MAX_CONN_IDLE_TIME`     | `1h` / `30m`            | > 0                                        | Connection recycling                         |
| `DATABASE_RUN_MIGRATIONS`                                        | `true`                  | bool                                       | Apply migrations on boot                     |
| `DATABASE_RUN_SEEDERS`                                           | `true`                  | bool                                       | Run module seeders on boot                   |
| `REDIS_URL`                                                      | none                    | **required**, URL                          | Redis connection string                      |
| `CACHE_TTL`                                                      | `60s`                   | > 0                                        | Cache-aside TTL                              |
| `ENABLED_MODULES`                                                | `*`                     | 1 or more                                  | Comma-separated module names, or `*` for all |

</details>

<details open>
<summary><b><img src="https://skillicons.dev/icons?i=nextjs" height="14" /> Web: <code>apps/web/.env.local</code></b></summary>

| Variable                 | Scope       | Rule                           | Description                        |
| ------------------------ | ----------- | ------------------------------ | ---------------------------------- |
| `NEXT_PUBLIC_APP_NAME`   | client      | non-empty                      | Brand name in the header and title |
| `NEXT_PUBLIC_APP_URL`    | client      | URL                            | Public URL, used for metadata      |
| `API_GRPC_URL`           | server only | URL                            | Address of the Go API              |
| `API_REQUEST_TIMEOUT_MS` | server only | positive int (default `10000`) | gRPC call timeout                  |
| `SKIP_ENV_VALIDATION`    | tooling     | `true`                         | Skip validation, for tooling only  |

</details>

<details>
<summary><b><img src="https://skillicons.dev/icons?i=docker" height="14" /> Docker Compose: <code>.env</code></b></summary>

| Variable                                              | Default                              | Description                   |
| ----------------------------------------------------- | ------------------------------------ | ----------------------------- |
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` | `postgres` / `postgres` / `app`      | Database credentials          |
| `POSTGRES_PORT` / `REDIS_PORT`                        | `5432` / `6379`                      | Host ports                    |
| `APP_NAME` / `WEB_URL`                                | `Monorepo` / `http://localhost:3000` | Build args for the web image  |
| `API_PORT` / `WEB_PORT`                               | `8080` / `3000`                      | Host ports for the full stack |

</details>

**Adding a variable:**

- **API:** add a field to the right struct in `apps/api/internal/config/config.go` with `env`, `envDefault` and `validate` tags, and add it to `apps/api/.env.example`.
- **Web:** add it to the schema and the values object in `apps/web/lib/env/server.ts`, or in `client.ts` for `NEXT_PUBLIC_*` variables. Then add it to `apps/web/.env.example`.

## 🏗️ Architecture

```text
┌──────────┐  HTTP/JSON  ┌─────────────────────────────┐  gRPC (HTTP/2)  ┌──────────────────────────────────┐
│ Browser  │ ──────────▶ │ Next.js route handler (BFF) │ ──────────────▶ │ Go API                           │
│ React +  │ ◀────────── │ asyncHandler · Zod          │ ◀────────────── │ interceptors: recovery · logging │
│ TanStack │  envelope   │ ApiResponse · getClient()   │  proto messages │ errors · timeout                 │
└──────────┘             └─────────────────────────────┘                 │                                  │
                                                                         │ controller → schema → service    │
                                                                         │                  │        │      │
                                                                         │             repository  cache    │
                                                                         └──────────────┬──────────┬────────┘
                                                                                        ▼          ▼
                                                                                   PostgreSQL    Redis
```

- **The browser never calls the Go API directly.** Next.js route handlers act as a backend-for-frontend, so secrets, auth and aggregation stay on the server.
- **Errors flow upward as values.** Repositories and services return `*apperror.Error`. The `Errors` interceptor turns it into a gRPC status code and attaches a `common.v1.ValidationErrorDetail` for field errors. The web app's `normalizeError` maps that to an `ApiError` with the right HTTP status and the per-field messages.
- **One response envelope everywhere:**

  ```json
  { "success": true, "data": {}, "meta": {}, "timestamp": "2026-01-01T00:00:00.000Z" }
  { "success": false, "error": { "code": "INVALID_ARGUMENT", "message": "Validation failed", "fields": [{ "field": "pageSize", "message": "..." }] }, "timestamp": "..." }
  ```

## 📦 Packages guide

### `apps/api`: Go gRPC API

<img src="https://skillicons.dev/icons?i=go,postgres,redis" height="32" />

**Request lifecycle:** `server` (CORS, HTTP/2) → `interceptor` chain → `controller` → `schema.Validate()` → `service` → `repository` and `cache` → `mapper` → protobuf response.

**Boot sequence** (`internal/app/app.go`):

1. Load and validate config.
2. Create the logger.
3. Connect to Postgres and run migrations.
4. Connect to Redis.
5. Build the router with interceptors.
6. Mount the enabled modules and run their seeders.
7. Serve, then shut down gracefully on SIGINT or SIGTERM.

**A module** implements two methods:

```go
type Module interface {
    Name() string                 // used by ENABLED_MODULES
    Routes(router *modules.Router) // mounts the generated Connect handler
}

type Seeder interface {            // optional
    Seed(ctx context.Context) error
}
```

**Each module has one file per layer:**

| File            | Layer      | Rule                                                             |
| --------------- | ---------- | ---------------------------------------------------------------- |
| `model.go`      | Domain     | Plain structs. No protobuf, no SQL.                              |
| `schema.go`     | Validation | Input structs with `validate` tags and a `Validate()` method     |
| `repository.go` | Data       | An interface plus a Postgres implementation. All SQL lives here. |
| `service.go`    | Business   | Orchestrates the repository and cache. Knows nothing about gRPC. |
| `controller.go` | Transport  | Proto in, schema validation, service call, proto out             |
| `mapper.go`     | Transport  | Domain to protobuf conversion                                    |
| `routes.go`     | Transport  | Mounts the handler on the router                                 |
| `seed.go`       | Data       | Idempotent seed data (optional)                                  |
| `module.go`     | Wiring     | Builds repository → service → controller                         |

**Migrations** live in `internal/database/migrations` as numbered goose SQL files (`00002_create_orders.sql`). They are embedded in the binary and applied on boot when `DATABASE_RUN_MIGRATIONS=true`.

### `apps/web`: Next.js app

<img src="https://skillicons.dev/icons?i=nextjs,react,ts,tailwind" height="32" />

| Folder             | Purpose                                                                                                           |
| ------------------ | ----------------------------------------------------------------------------------------------------------------- |
| `app/`             | Pages, layouts, `error.tsx`, `not-found.tsx`, and route handlers in `app/api/**/route.ts`                         |
| `components/`      | App-wide components: `providers.tsx` (theme, React Query, tooltips, toasts), `site-header.tsx`, `mode-toggle.tsx` |
| `features/<name>/` | One folder per feature, private except for its `index.ts`                                                         |
| `hooks/`           | Shared hooks                                                                                                      |
| `lib/api/`         | Error, response, handler, validation and HTTP client utilities                                                    |
| `lib/env/`         | Zod-validated env. `next.config.ts` imports both files, so invalid env fails `dev` and `build`.                   |
| `lib/grpc/`        | One HTTP/2 transport per process, and a cached typed client per service                                           |
| `config/`          | Static site configuration                                                                                         |

**Feature folder layout:**

```text
features/users/
├── api/users.api.ts                  Browser → route handler calls (httpClient)
├── components/                       UI (client components)
├── hooks/use-search-users.ts         TanStack Query hooks and query keys
├── schemas/search-users.schema.ts    Zod schemas shared by server and client
├── server/user.service.ts            Server-only gRPC calls (getClient)
├── server/user.mapper.ts             Protobuf → DTO mapping
├── types/user.types.ts               Serializable DTOs
└── index.ts                          Public exports
```

### `packages/proto`: protobuf contracts

<img src="https://skillicons.dev/icons?i=go,ts" height="32" />

| Path                              | Purpose                                                             |
| --------------------------------- | ------------------------------------------------------------------- |
| `definitions/<domain>/v1/*.proto` | Source of truth for every service                                   |
| `definitions/common/v1/`          | Shared messages: `PageRequest`, `PageInfo`, `ValidationErrorDetail` |
| `gen/go/`                         | Generated Go code (`protoc-gen-go` + `protoc-gen-connect-go`)       |
| `gen/ts/`                         | Generated TypeScript (`protoc-gen-es` v2)                           |
| `buf.yaml` / `buf.gen.yaml`       | Lint, breaking-change and generation config                         |

```bash
pnpm generate                                   # regenerate Go and TS
pnpm --filter @workspace/proto lint             # buf lint
pnpm --filter @workspace/proto format           # buf format -w
pnpm --filter @workspace/proto breaking         # breaking-change check against git
```

**Using the generated code:**

```go
import (
    userv1 "github.com/go-grpc-next-monorepo/packages/proto/gen/go/user/v1"
    "github.com/go-grpc-next-monorepo/packages/proto/gen/go/user/v1/userv1connect"
)
```

```ts
import { UserService, type User } from "@workspace/proto/user/v1/user_pb"
```

The generated code is committed, so the apps build without Buf. The Go plugins are pinned as `tool` dependencies in `packages/proto/go.mod`, and Buf and `protoc-gen-es` come from npm. **No global installs are needed.**

### `packages/ui`: shadcn/ui design system

<img src="https://skillicons.dev/icons?i=react,tailwind" height="32" />

Ships **every shadcn/ui component** (Radix base, Nova style, neutral palette), plus hooks, `cn()` and the global Tailwind v4 stylesheet with light and dark tokens.

```tsx
import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { useIsMobile } from "@workspace/ui/hooks/use-mobile"
import { cn } from "@workspace/ui/lib/utils"
```

**Adding components.** Run the shadcn CLI through the web app, which is monorepo-aware. Primitives go into `packages/ui`; app-specific blocks go into `apps/web`.

```bash
pnpm ui:add button                               # official component
pnpm ui:add @magicui/marquee                     # any library from the shadcn registry directory
pnpm ui:add https://example.com/r/widget.json    # any registry item URL
```

**Third-party or private registries.** Libraries built on the shadcn CLI work the same way. To add a custom namespace, put it in **both** `apps/web/components.json` and `packages/ui/components.json`:

```json
{
  "registries": {
    "@acme": "https://registry.acme.com/r/{name}.json"
  }
}
```

Then run `pnpm ui:add @acme/fancy-card`.

**Theming.** Edit the CSS variables in `packages/ui/styles/globals.css`. Every app picks up the change.

### `packages/eslint-config` and `packages/typescript-config`

| Package                        | Exports                                          | Used by                   |
| ------------------------------ | ------------------------------------------------ | ------------------------- |
| `@workspace/eslint-config`     | `base`, `next-js`, `react-internal` flat configs | `apps/web`, `packages/ui` |
| `@workspace/typescript-config` | `base.json`, `nextjs.json`, `react-library.json` | Every TS workspace        |

A new TS package only needs `"extends": "@workspace/typescript-config/react-library.json"` in its `tsconfig.json`.

## 🛠️ Utilities reference

### <img src="https://skillicons.dev/icons?i=go" height="20" /> Go (`apps/api/pkg`)

**`apperror`: typed errors.** Return them from any layer. They map automatically to gRPC codes and HTTP statuses.

```go
return apperror.NotFound("user")                                     // NOT_FOUND / 404
return apperror.InvalidArgument("bad input", apperror.FieldError{Field: "email", Message: "is required"})
return apperror.Unauthenticated("token expired")                     // UNAUTHENTICATED / 401
return apperror.Internal(err)                                        // INTERNAL / 500, cause is logged, not exposed
```

**`validator`: struct validation** with readable, per-field messages.

```go
type CreateOrderInput struct {
    Email  string `json:"email" validate:"required,email"`
    Amount int    `json:"amount" validate:"gte=1"`
}
if err := validator.Struct(input); err != nil { return nil, err }
```

**`pagination`: consistent paging.**

```go
page := pagination.New(int(req.Msg.GetPagination().GetPage()), int(req.Msg.GetPagination().GetPageSize()))
rows := query(page.Limit(), page.Offset())
info := page.Info(total) // Page, PageSize, TotalItems, TotalPages, HasNext, HasPrevious
```

**`cache.Remember`: typed cache-aside.** Redis failures degrade to a direct load and never fail the request.

```go
result, err := cache.Remember(ctx, s.cache, "orders:"+id, func(ctx context.Context) (Order, error) {
    return s.repository.FindByID(ctx, id)
})
```

**`handler` + `response`: plain HTTP endpoints** (webhooks, probes). This is the Go version of `asyncHandler`.

```go
mux.HandleFunc("POST /webhooks/stripe", handler.Handle(func(w http.ResponseWriter, r *http.Request) error {
    if err := verify(r); err != nil {
        return apperror.Unauthenticated("invalid signature")
    }
    response.OK(w, map[string]string{"status": "received"})
    return nil
}))
```

**`interceptor`:** `Recovery`, `Logging`, `Errors` and `Timeout` are applied to every RPC in `internal/app/app.go`. Add your own (auth, tracing, rate limiting) to the same `connect.WithInterceptors(...)` call.

### <img src="https://skillicons.dev/icons?i=ts" height="20" /> TypeScript (`apps/web/lib`)

**`asyncHandler` + `ApiResponse` + `validate`: route handlers.**

```ts
// app/api/orders/route.ts
export const GET = asyncHandler(async (request) => {
  const input = validateQuery(request, listOrdersSchema) // 400 with field errors if invalid
  const result = await listOrders(input) // gRPC errors are mapped automatically
  return ApiResponse.success(result)
})

export const POST = asyncHandler(async (request) => {
  const input = await validateBody(request, createOrderSchema)
  return ApiResponse.created(await createOrder(input))
})

// dynamic segments get a typed context
export const DELETE = asyncHandler<RouteContext<"/api/orders/[id]">>(
  async (_req, ctx) => {
    const { id } = validate(orderIdSchema, await ctx.params)
    await deleteOrder(id)
    return ApiResponse.noContent()
  }
)
```

**`ApiError`: throw anywhere** on the server. It is serialized into the standard envelope.

```ts
throw ApiError.notFound("Order") // 404 NOT_FOUND
throw ApiError.forbidden() // 403 PERMISSION_DENIED
throw ApiError.badRequest("Invalid", [{ field: "email", message: "Required" }])
```

**`getClient`: typed gRPC clients** for server-only code. They share one HTTP/2 transport.

```ts
import "server-only"
import { OrderService } from "@workspace/proto/order/v1/order_pb"
import { getClient } from "@/lib/grpc/client"

const orders = getClient(OrderService)
const response = await orders.listOrders({
  pagination: { page: 1, pageSize: 20 },
})
```

**`httpClient`: browser fetch** that unwraps the envelope and throws `ApiError` on failure.

```ts
const { data } = await httpClient.get<Order[]>("/api/orders", {
  params: { page: 1 },
  signal,
})
await httpClient.post<Order>("/api/orders", { body: { email, amount } })
```

**`serverEnv` / `clientEnv`: typed, validated env.**

```ts
import { serverEnv } from "@/lib/env/server" // server only
import { clientEnv } from "@/lib/env/client" // safe anywhere
```

## ➕ Adding a feature (step by step)

The example below adds an **orders** feature end to end.

<details open>
<summary><b>1️⃣ Define the contract</b></summary>

Create `packages/proto/definitions/order/v1/order.proto`:

```proto
syntax = "proto3";

package order.v1;

import "common/v1/pagination.proto";

service OrderService {
  rpc ListOrders(ListOrdersRequest) returns (ListOrdersResponse);
}

message Order {
  string id = 1;
  string email = 2;
  int64 amount = 3;
}

message ListOrdersRequest {
  common.v1.PageRequest pagination = 1;
}

message ListOrdersResponse {
  repeated Order orders = 1;
  common.v1.PageInfo page_info = 2;
}
```

Then run `pnpm generate`.

</details>

<details open>
<summary><b>2️⃣ Add the database migration</b></summary>

Create `apps/api/internal/database/migrations/00002_create_orders.sql`:

```sql
-- +goose Up
CREATE TABLE IF NOT EXISTS orders (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email      TEXT        NOT NULL,
    amount     BIGINT      NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS orders;
```

</details>

<details open>
<summary><b>3️⃣ Build the API module</b></summary>

Copy `apps/api/internal/modules/user` to `apps/api/internal/modules/order`. Rename the types and adapt each layer file. The controller implements the generated `orderv1connect.OrderServiceHandler`, and `routes.go` mounts it:

```go
func (m *Module) Routes(router *modules.Router) {
    path, handler := orderv1connect.NewOrderServiceHandler(m.controller, router.Options()...)
    router.Mount(orderv1connect.OrderServiceName, path, handler)
}
```

Register the module in `apps/api/internal/app/registry.go`:

```go
return []modules.Module{
    user.New(deps),
    order.New(deps),
}
```

</details>

<details open>
<summary><b>4️⃣ Build the web feature</b></summary>

1. Create `apps/web/features/orders/` with the same layout as `features/users`.
2. Call the API in `server/order.service.ts` with `getClient(OrderService)`.
3. Expose it from `app/api/orders/route.ts` with `asyncHandler`.
4. Consume it in a client component through a TanStack Query hook.

</details>

<details open>
<summary><b>5️⃣ Verify</b></summary>

```bash
pnpm lint && pnpm typecheck && pnpm build
```

</details>

## 🧹 Removing the demo feature

The user search is fully isolated. Pick one option:

| Goal                           | What to do                                                                                                                                                                                                               |
| ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **Turn it off, keep the code** | Set `ENABLED_MODULES` to your own modules, and replace `<UserSearch />` in `apps/web/app/page.tsx`                                                                                                                       |
| **Unregister it**              | Remove `user.New(deps),` from `apps/api/internal/app/registry.go` and the `<UserSearch />` import from the home page                                                                                                     |
| **Delete it completely**       | Delete `apps/api/internal/modules/user`, `apps/web/features/users`, `apps/web/app/api/users`, `packages/proto/definitions/user`, and `00001_create_users.sql` (before your first real deploy). Then run `pnpm generate`. |

## 🐳 Docker and production

```bash
pnpm docker:up      # Postgres and Redis for local development
pnpm docker:app     # full stack: Postgres, Redis, API (:8080), web (:3000)
pnpm docker:down    # stop everything (volumes are kept)
```

| Image                 | Base                                               | Highlights                                                            |
| --------------------- | -------------------------------------------------- | --------------------------------------------------------------------- |
| `apps/api/Dockerfile` | `golang:1.25-alpine` → `distroless/static:nonroot` | Static binary, about 43 MB, cached module downloads, non-root         |
| `apps/web/Dockerfile` | `node:24-alpine`                                   | `turbo prune`, cached pnpm store, Next.js standalone output, non-root |

Both images build from the **repository root**: `docker build -f apps/api/Dockerfile .`

**Production checklist:**

- ✅ Set `APP_ENV=production` and `LOG_FORMAT=json`.
- ✅ Use strong database credentials and `sslmode=require` in `DATABASE_URL`.
- ✅ Point `CORS_ALLOWED_ORIGINS` at your real domains.
- ✅ Consider `GRPC_REFLECTION=false` on public endpoints.
- ✅ Run migrations from a single release job (`DATABASE_RUN_MIGRATIONS=true` on one instance), and set `DATABASE_RUN_SEEDERS=false`.
- ✅ Wire the probes: API `GET /healthz` (liveness) and `GET /readyz` (readiness), gRPC `grpc.health.v1.Health/Check`, web `GET /api/health`.
- ✅ SIGTERM drains in-flight requests within `HTTP_SHUTDOWN_TIMEOUT`.

## 📈 Scaling to microservices

Modules depend only on the `modules.Module` contract, so **the same image can run as many independent services:**

```bash
ENABLED_MODULES=users  ./api   # user-service deployment
ENABLED_MODULES=orders ./api   # order-service deployment
```

- **Routing:** put a gRPC-aware load balancer or service mesh (Envoy, Linkerd, Istio, NGINX) in front, and route by path prefix: `/user.v1.UserService/*` and `/order.v1.OrderService/*`.
- **Extraction:** when a module outgrows the shared binary, move it to `apps/<service>/` with its own `cmd/server`. The proto contract and the web client do not change.
- **Horizontal scale:** the API is stateless. Add replicas freely, and size `DATABASE_MAX_CONNS` per instance against Postgres `max_connections`, or put PgBouncer in front.
- **Read scaling:** add read replicas inside the repository layer. Services and controllers do not change.

## 🤖 CI/CD

`.github/workflows/ci.yml` runs on every push and pull request:

| Job          | Steps                                                                   |
| ------------ | ----------------------------------------------------------------------- |
| **Protobuf** | `buf lint`, regenerate, and fail if `packages/proto/gen` is out of date |
| **API**      | `gofmt` check, `go vet`, `go build`                                     |
| **Web**      | `lint`, `typecheck` and `build` for `web` and `@workspace/ui`           |

Dependabot (`.github/dependabot.yml`) opens weekly updates for npm, Go modules, Docker base images and GitHub Actions. PR and issue templates live in `.github/`.

## 🩺 Troubleshooting

<details>
<summary><b>The API exits with <code>invalid environment</code></b></summary>

The message lists every invalid variable. Run `pnpm env:init`, or compare `apps/api/.env` with `apps/api/.env.example`.

</details>

<details>
<summary><b><code>ping database</code> or <code>ping redis</code> fails on startup</b></summary>

Start the containers with `pnpm docker:up`, then wait for them to become healthy (`docker compose ps`). If you changed ports in `.env`, update `DATABASE_URL` and `REDIS_URL` to match.

</details>

<details>
<summary><b>The web app shows "Unable to load users"</b></summary>

The API is not reachable at `API_GRPC_URL`. Check that it is running with `curl http://localhost:8080/healthz`.

</details>

<details>
<summary><b>Port 8080 or 3000 is already in use</b></summary>

Stop the other process, or change `HTTP_PORT` and `API_GRPC_URL` (API), or run `pnpm dev:web -- -p 3001` (web).

On Windows, find the owner with `netstat -ano | findstr :8080`.

</details>

<details>
<summary><b>The editor shows errors in <code>go.mod</code> or Go files</b></summary>

- Make sure your installed Go is **1.25 or newer** (`go version`). The modules declare `go 1.25.0`, and every dependency is pinned to a version compatible with it.
- Open the **repository root** in your editor, so gopls picks up `go.work`, which links `apps/api` and `packages/proto`.

</details>

<details>
<summary><b>I changed a <code>.proto</code> file and the types are stale</b></summary>

Run `pnpm generate`, then restart the TypeScript server in your editor.

</details>

<details>
<summary><b>A shadcn component import cannot be resolved</b></summary>

Always add components with `pnpm ui:add <name>` from the root, so they land in `packages/ui/components`. Import them as `@workspace/ui/components/<name>`.

</details>

---

<div align="center">

Built with <img src="https://skillicons.dev/icons?i=go" height="14" /> Go, <img src="https://skillicons.dev/icons?i=nextjs" height="14" /> Next.js and <img src="https://skillicons.dev/icons?i=react" height="14" /> shadcn/ui on <img src="https://img.shields.io/badge/-Turborepo-EF4444?logo=turborepo&logoColor=white" height="14" /> Turborepo.

</div>
