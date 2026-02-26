# Generic Store — AI / LLM Agent Instructions
# This file provides operational guidance for AI coding assistants
# (Copilot, Cursor, Cody, Aider, etc.) working in this codebase.

## Project Overview
Generic online store built as a **Go gRPC microservices backend** with a **React frontend**.
PostgreSQL runs natively on the host (localhost:5432) — it is NOT containerised.
The project is a learning exercise for Go + gRPC + microservices architecture.

## Golden Rules
1. **Always read `ARCHITECTURE.md` first** for the complete project map.
2. **Each microservice is its own `main` package** under `backend/services/<name>/`.
3. **Proto files are the source of truth** for gRPC APIs — edit `.proto` then regenerate.
4. **Do NOT add a database** to docker-compose — PostgreSQL is already running on the host.
5. **Use `host.docker.internal`** (Docker) or `host.minikube.internal` (K8s) to reach the host DB.
6. **Write comprehensive code comments** — this is a learning project. Every function, type, and non-trivial block should be commented.

## Code Conventions

### Go (Backend)
- Go 1.24+, module path: `generic-store/backend`
- Each service directory: `main.go` (entry), `service.go` (gRPC handlers), `repository.go` (SQL)
- DSN format: `host=... port=... user=... password=... dbname=... sslmode=disable`
- Environment variables loaded via `getEnv(key, defaultValue)` helper
- Error handling: always use `google.golang.org/grpc/status` with appropriate codes
- No ORM — use `database/sql` with raw SQL queries
- Proto stubs live in `proto/<service>/` — generated with `make proto`

### React (Frontend)
- Create React App (CRA) with React 18
- API calls via Axios instance in `src/services/api.js`
- Auth state managed by `AuthContext` (React Context API)
- JWT stored in `localStorage`
- Component naming: PascalCase, one component per file
- Routing in `App.js` with `ProtectedRoute` / `AdminRoute` wrappers

## Common Tasks

### Add a new gRPC endpoint
1. Edit the relevant `proto/<service>/<service>.proto`
2. Run `cd backend && make proto` to regenerate Go stubs
3. Implement the handler in `services/<service>/service.go`
4. If it needs a new SQL query, add it to `repository.go`
5. Add the REST endpoint in `services/api-gateway/<service>_handler.go`
6. Wire the route in `services/api-gateway/main.go`

### Add a new React page
1. Create `frontend/src/components/PageName.js`
2. Add a `<Route>` entry in `frontend/src/App.js`
3. If it needs auth, wrap with `<ProtectedRoute>` or `<AdminRoute>`
4. Use `api.get()` / `api.post()` from `src/services/api.js` for API calls

### Add a new database table
1. Add the SQL to `backend/migrations/001_init.sql` (or a new migration file)
2. Run the migration manually: `psql -h localhost -U postgres -f backend/migrations/<file>.sql`
3. Add repository methods in the relevant service's `repository.go`

### Build & deploy to minikube
1. `minikube start`
2. `.\k8s\deploy.ps1`
3. `minikube service frontend -n generic-store`

## File Index (Key Files)

| File | Purpose |
|------|---------|
| `ARCHITECTURE.md` | Full architecture docs, schemas, API endpoints |
| `backend/go.mod` | Go module definition |
| `backend/Makefile` | Build commands, proto generation |
| `backend/.env` | Environment variables |
| `backend/docker-compose.yml` | Backend-only Docker Compose |
| `docker-compose.yml` | Full-stack Docker Compose |
| `k8s/deploy.ps1` | Minikube deployment script |
| `backend/proto/*/` | gRPC service definitions (.proto) |
| `backend/services/*/main.go` | Service entry points |
| `backend/services/*/service.go` | gRPC handler implementations |
| `backend/services/*/repository.go` | SQL data access |
| `backend/services/api-gateway/main.go` | HTTP router + routes |
| `frontend/src/App.js` | React routing |
| `frontend/src/services/api.js` | Axios HTTP client |

## Troubleshooting
- **Proto compile errors**: Ensure `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc` are installed.
- **"no required module provides package"**: Run `cd backend && go mod tidy`.
- **DB connection refused**: Ensure PostgreSQL is running on localhost:5432 and the 3 databases exist.
- **Docker "host.docker.internal" not resolving**: Add `extra_hosts: ["host.docker.internal:host-gateway"]` to docker-compose.
