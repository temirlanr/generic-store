# Generic Online Store

A full-stack online store built with **Go gRPC microservices** (backend) and **React** (frontend). Designed as a learning project for microservices architecture, gRPC communication, and role-based access control.

---

## Architecture Overview

```
┌─────────────┐     HTTP/REST     ┌──────────────┐     gRPC      ┌─────────────────┐
│   React UI  │ ◄───────────────► │  API Gateway │ ◄────────────► │  Auth Service   │ :50051
│   (port 3000)│                  │  (port 8080) │               │  (PostgreSQL)    │
└─────────────┘                   │              │     gRPC      ├─────────────────┤
                                  │              │ ◄────────────► │ Product Service │ :50052
                                  │              │               │  (PostgreSQL)    │
                                  │              │     gRPC      ├─────────────────┤
                                  │              │ ◄────────────► │  Order Service  │ :50053
                                  │              │               │  (PostgreSQL)    │
                                  │              │     gRPC      ├─────────────────┤
                                  │              │ ◄────────────► │ Ranking Service │ :50054
                                  └──────────────┘               │  (Placeholder)   │
                                                                  └─────────────────┘
```

### Microservices

| Service | Port | Description |
|---------|------|-------------|
| **API Gateway** | 8080 | REST HTTP gateway that translates HTTP requests to gRPC calls |
| **Auth Service** | 50051 | User registration, login, JWT token management, role-based access |
| **Product Service** | 50052 | Product catalog CRUD, Kaggle dataset import |
| **Order Service** | 50053 | Order creation, order history, status management |
| **Ranking Service** | 50054 | Learning-to-Rank placeholder (returns mock rankings) |

### Technology Stack

- **Backend:** Go 1.24, gRPC, Protocol Buffers
- **Frontend:** React 18, React Router, Axios
- **Database:** PostgreSQL 16 (running natively on host, NOT containerised)
- **Auth:** JWT (JSON Web Tokens), bcrypt password hashing
- **Dataset Parsing:** excelize (for .xlsx files)
- **Containers:** Docker multi-stage builds, Docker Compose
- **Orchestration:** Kubernetes via Minikube

---

## Prerequisites

1. **Go 1.24+** — [Download](https://go.dev/dl/)
2. **Node.js 18+** — [Download](https://nodejs.org/)
3. **PostgreSQL 16** — Running on `localhost:5432`
4. **Protocol Buffers Compiler (protoc)** — `winget install Google.Protobuf`
5. **Go protoc plugins:**
   ```bash
   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
   ```
6. **Docker** — [Download](https://docs.docker.com/get-docker/)
7. **Minikube** (optional, for K8s deployment) — `winget install Kubernetes.minikube`

---

## Getting Started

### Option A: Local Development (no containers)

```bash
# 1. Initialise databases (run once)
cd backend
psql -h localhost -U postgres -f migrations/001_init.sql

# 2. Generate gRPC code from proto files
make proto

# 3. Install Go dependencies
go mod tidy

# 4. Start each service (5 separate terminals)
make run-auth       # Terminal 1
make run-product    # Terminal 2
make run-order      # Terminal 3
make run-ranking    # Terminal 4
make run-gateway    # Terminal 5

# 5. Start the frontend (separate terminal)
cd ../frontend
npm install
npm start
```

The React app opens at `http://localhost:3000`.

### Option B: Docker Compose

```bash
# Ensure PostgreSQL is running on the host first
psql -h localhost -U postgres -f backend/migrations/001_init.sql

# From project root — starts all backend services + frontend
docker-compose up --build

# Frontend → http://localhost:3000
# API Gateway → http://localhost:8080
```

### Option C: Minikube (Kubernetes)

```powershell
# 1. Ensure PostgreSQL is running and databases are initialised
psql -h localhost -U postgres -f backend/migrations/001_init.sql

# 2. Start minikube
minikube start

# 3. Run the deployment script
.\k8s\deploy.ps1

# 4. Open the frontend
minikube service frontend -n generic-store
```

---

## Default Accounts

| Email | Password | Role |
|-------|----------|------|
| admin@store.com | admin123 | admin |

Register new accounts through the UI or the API.

---

## API Endpoints

### Public (no authentication)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/auth/register` | Register a new account |
| POST | `/api/auth/login` | Login and get JWT token |
| GET | `/api/products` | Browse products (paginated) |
| GET | `/api/products/:id` | Get product details |

### Authenticated (JWT required)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/auth/me` | Get current user profile |
| POST | `/api/orders` | Place a new order |
| GET | `/api/orders` | List own orders |
| GET | `/api/orders/:id` | Get order details |
| POST | `/api/rankings` | Get ranked products (LTR) |

### Admin Only (JWT + admin role)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/admin/users` | List all users |
| POST | `/api/admin/products` | Create a product |
| PUT | `/api/admin/products/:id` | Update a product |
| DELETE | `/api/admin/products/:id` | Delete a product |
| POST | `/api/admin/products/import` | Import Kaggle dataset |
| GET | `/api/admin/orders` | List all orders |
| PUT | `/api/admin/orders/:id/status` | Update order status |
| POST | `/api/admin/ranking/train` | Train ranking model |
| GET | `/api/admin/ranking/status` | Get model status |

---

## Importing the Kaggle Dataset

1. Download the **Online Retail** dataset from Kaggle (`.xlsx` format)
2. Place it on the server (e.g., `C:\data\online_retail.xlsx`)
3. Login as admin and go to **Admin Panel → Import Dataset**
4. Enter the file path and click **Import**

The importer reads both sheets ("Year 2009-2010" and "Year 2010-2011") and:
- Creates/updates products by `stock_code` (deduplication)
- Stores raw invoice records for analysis

Expected columns: `Invoice`, `StockCode`, `Description`, `Quantity`, `InvoiceDate`, `Price`, `Customer ID`, `Country`

---

## Role-Based Access Control

| Feature | User | Admin |
|---------|------|-------|
| Browse products | Yes | Yes |
| View product details | Yes | Yes |
| Add to cart & place orders | Yes | Yes |
| View own order history | Yes | Yes |
| Import dataset | No | Yes |
| Create/edit/delete products | No | Yes |
| View all orders | No | Yes |
| Update order status | No | Yes |
| View all users | No | Yes |
| Manage ranking model | No | Yes |

---

## Learning-to-Rank (LTR) Placeholder

The Ranking Service is a placeholder for future ML model integration. Currently returns mock relevance scores.

**Future implementation ideas:**
- **LambdaMART:** Gradient-boosted tree model (XGBoost/LightGBM)
- **RankNet:** Neural network pairwise ranking
- **Click-through rate prediction:** Based on user behavior logs
- **Personalized re-ranking:** User-specific product ordering

To integrate a real model:
1. Train a model using click logs from the `invoices` table
2. Implement the `GetRankings` RPC to run inference
3. Call a Python ML service via gRPC or embed a Go ML library

---

## Project Structure

```
generic-store/
├── README.md                          # This file
├── ARCHITECTURE.md                    # Full architecture docs (for LLMs)
├── AGENTS.md                          # AI/LLM agent instructions
├── .cursorrules                       # Cursor AI context
├── .github/copilot-instructions.md    # GitHub Copilot context
├── docker-compose.yml                 # Root compose: all services + frontend
├── k8s/                               # Kubernetes manifests for minikube
│   ├── namespace.yaml
│   ├── configmap.yaml
│   ├── secrets.yaml
│   ├── auth-service.yaml
│   ├── product-service.yaml
│   ├── order-service.yaml
│   ├── ranking-service.yaml
│   ├── api-gateway.yaml
│   ├── frontend.yaml
│   └── deploy.ps1                     # One-click minikube deployment
├── backend/
│   ├── go.mod                         # Go module definition
│   ├── Makefile                       # Build and generation commands
│   ├── docker-compose.yml             # Backend-only Docker Compose
│   ├── .env                           # Environment configuration
│   ├── .dockerignore
│   ├── migrations/
│   │   └── 001_init.sql               # Database schema initialization
│   ├── proto/                         # Protocol Buffer definitions
│   │   ├── auth/auth.proto            # Auth service interface
│   │   ├── product/product.proto      # Product service interface
│   │   ├── order/order.proto          # Order service interface
│   │   └── ranking/ranking.proto      # Ranking service interface
│   └── services/
│       ├── api-gateway/               # HTTP REST ↔ gRPC translator
│       │   ├── main.go                # Gateway entry point, routing
│       │   ├── middleware.go          # JWT auth middleware
│       │   ├── auth_handler.go        # Auth HTTP handlers
│       │   ├── product_handler.go     # Product HTTP handlers
│       │   ├── order_handler.go       # Order HTTP handlers
│       │   ├── ranking_handler.go     # Ranking HTTP handlers
│       │   └── Dockerfile
│       ├── auth/                      # Authentication microservice
│       │   ├── main.go                # Service entry point
│       │   ├── service.go             # Business logic (gRPC impl)
│       │   ├── repository.go          # Database access layer
│       │   └── Dockerfile
│       ├── product/                   # Product catalog microservice
│       │   ├── main.go                # Service entry point
│       │   ├── service.go             # Business logic (gRPC impl)
│       │   ├── repository.go          # Database access layer
│       │   ├── importer.go            # Kaggle .xlsx dataset parser
│       │   └── Dockerfile
│       ├── order/                     # Order management microservice
│       │   ├── main.go                # Service entry point
│       │   ├── service.go             # Business logic (gRPC impl)
│       │   ├── repository.go          # Database access layer
│       │   └── Dockerfile
│       └── ranking/                   # LTR placeholder microservice
│           ├── main.go                # Service entry point
│           ├── service.go             # Mock ranking logic
│           └── Dockerfile
├── frontend/
│   ├── package.json                   # Node.js dependencies
│   ├── Dockerfile                     # Multi-stage: build → nginx
│   ├── nginx.conf                     # SPA fallback + /api proxy
│   ├── .dockerignore
│   ├── public/
│   │   └── index.html                # HTML entry point
│   └── src/
│       ├── index.js                   # React entry point
│       ├── App.js                     # Main app with routing
│       ├── App.css                    # Global styles
│       ├── services/
│       │   └── api.js                 # HTTP API client (axios)
│       ├── context/
│       │   └── AuthContext.js         # Global auth state management
│       └── components/
│           ├── Navbar.js              # Navigation bar
│           ├── Login.js               # Login page
│           ├── Register.js            # Registration page
│           ├── ProductList.js         # Product catalog grid
│           ├── ProductDetail.js       # Single product view
│           ├── Cart.js                # Shopping cart
│           ├── OrderHistory.js        # User's order history
│           └── AdminPanel.js          # Admin dashboard
```

---

## Environment Variables

Configured in `backend/.env`:

| Variable | Default | Description |
|----------|---------|-------------|
| `JWT_SECRET` | `super-secret-jwt-key-change-me` | JWT signing secret |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `postgres` | Database user |
| `DB_PASSWORD` | `postgres` | Database password |
| `AUTH_DB_NAME` | `auth_db` | Auth service database |
| `PRODUCT_DB_NAME` | `product_db` | Product service database |
| `ORDER_DB_NAME` | `order_db` | Order service database |
| `API_GATEWAY_PORT` | `8080` | Gateway HTTP port |
| `AUTH_SERVICE_PORT` | `50051` | Auth gRPC port |
| `PRODUCT_SERVICE_PORT` | `50052` | Product gRPC port |
| `ORDER_SERVICE_PORT` | `50053` | Order gRPC port |
| `RANKING_SERVICE_PORT` | `50054` | Ranking gRPC port |
