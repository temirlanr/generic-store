# Generic Store — Architecture Document
# This file is optimised for AI/LLM code assistants so they can quickly
# understand the project structure, conventions, and data flows.

## 1. High-Level Architecture

```
┌─────────────┐       HTTP REST        ┌──────────────┐      gRPC       ┌──────────────────────────────────────────┐
│  React SPA  │ ────────────────────▶   │  API Gateway │ ──────────────▶ │  Microservices                           │
│  (port 3000)│                         │  (port 8080) │                 │  ┌─────────┐  ┌─────────┐  ┌──────────┐ │
└─────────────┘                         └──────────────┘                 │  │  Auth   │  │ Product │  │  Order   │ │
                                                                        │  │ :50051  │  │ :50052  │  │ :50053   │ │
                                                                        │  └────┬────┘  └────┬────┘  └────┬─────┘ │
                                                                        │       │            │            │       │
                                                                        │  ┌────▼────────────▼────────────▼─────┐ │
                                                                        │  │  PostgreSQL (host localhost:5432)  │ │
                                                                        │  │  auth_db | product_db | order_db  │ │
                                                                        │  └────────────────────────────────────┘ │
                                                                        │  ┌──────────┐                          │
                                                                        │  │ Ranking  │  (no DB, placeholder)    │
                                                                        │  │ :50054   │                          │
                                                                        │  └──────────┘                          │
                                                                        └──────────────────────────────────────────┘
```

## 2. Tech Stack

| Layer      | Technology              | Notes                                  |
|------------|-------------------------|----------------------------------------|
| Frontend   | React 18, React Router  | CRA, Axios HTTP client                 |
| Gateway    | Go, Gin framework       | REST → gRPC bridge, CORS, JWT middleware |
| Services   | Go, gRPC, Protocol Buffers | Each service owns its own DB schema  |
| Database   | PostgreSQL 16           | Running natively on host, 3 databases  |
| Auth       | JWT (HS256), bcrypt     | 24h token expiry                       |
| Containers | Docker, Docker Compose  | Multi-stage builds, alpine images      |
| Orchestration | Kubernetes / Minikube | K8s manifests in `k8s/`               |
| Data import| excelize (Go)           | Parses Kaggle .xlsx retail datasets    |

## 3. Directory Structure

```
generic-store/
├── docker-compose.yml          # Root compose: all backend + frontend
├── k8s/                        # Kubernetes manifests for minikube
│   ├── namespace.yaml
│   ├── configmap.yaml
│   ├── secrets.yaml
│   ├── auth-service.yaml
│   ├── product-service.yaml
│   ├── order-service.yaml
│   ├── ranking-service.yaml
│   ├── api-gateway.yaml
│   ├── frontend.yaml
│   └── deploy.ps1              # One-click minikube deployment script
│
├── backend/
│   ├── go.mod / go.sum         # Go module definition
│   ├── docker-compose.yml      # Backend-only compose (no DB)
│   ├── .env                    # Environment variables
│   ├── Makefile                # Build/run/proto generation tasks
│   ├── .dockerignore
│   ├── migrations/
│   │   └── 001_init.sql        # DB schema creation (run manually)
│   ├── proto/                  # Protocol Buffer definitions
│   │   ├── auth/auth.proto     #   → generates auth.pb.go, auth_grpc.pb.go
│   │   ├── product/product.proto
│   │   ├── order/order.proto
│   │   └── ranking/ranking.proto
│   └── services/
│       ├── auth/               # Auth microservice (gRPC :50051)
│       │   ├── main.go         #   entry point, DB connection
│       │   ├── service.go      #   gRPC handlers (Register, Login, Validate…)
│       │   ├── repository.go   #   SQL queries against auth_db.users
│       │   └── Dockerfile
│       ├── product/            # Product microservice (gRPC :50052)
│       │   ├── main.go
│       │   ├── service.go
│       │   ├── repository.go
│       │   ├── importer.go     #   .xlsx parser for Kaggle dataset
│       │   └── Dockerfile
│       ├── order/              # Order microservice (gRPC :50053)
│       │   ├── main.go
│       │   ├── service.go
│       │   ├── repository.go
│       │   └── Dockerfile
│       ├── ranking/            # Ranking microservice (gRPC :50054, placeholder)
│       │   ├── main.go
│       │   ├── service.go
│       │   └── Dockerfile
│       └── api-gateway/        # HTTP API Gateway (:8080)
│           ├── main.go         #   router setup, gRPC client connections
│           ├── middleware.go   #   JWT auth + admin-role middleware
│           ├── auth_handler.go
│           ├── product_handler.go
│           ├── order_handler.go
│           ├── ranking_handler.go
│           └── Dockerfile
│
└── frontend/
    ├── package.json            # CRA project, proxy → localhost:8080
    ├── Dockerfile              # Multi-stage: build → nginx
    ├── nginx.conf              # SPA fallback + /api proxy
    ├── .dockerignore
    ├── public/
    │   └── index.html
    └── src/
        ├── index.js
        ├── App.js              # React Router routes
        ├── App.css
        ├── services/
        │   └── api.js          # Axios instance with JWT interceptor
        ├── context/
        │   └── AuthContext.js  # React context for auth state
        └── components/
            ├── Navbar.js
            ├── Login.js
            ├── Register.js
            ├── ProductList.js
            ├── ProductDetail.js
            ├── Cart.js
            ├── OrderHistory.js
            └── AdminPanel.js
```

## 4. Data Flow

### Authentication Flow
1. User submits credentials → `POST /api/auth/login` (API Gateway)
2. Gateway calls `AuthService.Login` via gRPC
3. Auth service checks bcrypt hash, generates JWT (HS256, 24h)
4. JWT returned to frontend, stored in `localStorage`
5. Subsequent requests include `Authorization: Bearer <token>`
6. Gateway middleware validates JWT via `AuthService.ValidateToken`

### Product Browsing Flow
1. `GET /api/products?page=1&limit=20&search=mug`
2. Gateway calls `ProductService.ListProducts` gRPC
3. Product service queries `product_db.products` with SQL LIKE + pagination
4. Results returned as JSON to frontend

### Order Flow
1. Frontend `POST /api/orders` with `{ items: [{ product_id, quantity }] }`
2. Gateway extracts `user_id` from JWT, forwards to `OrderService.CreateOrder`
3. Order service uses a DB transaction to create order + order_items
4. Total is calculated server-side (currently uses mock price 1.99 per item)

### Dataset Import Flow (Admin)
1. Admin uploads .xlsx → `POST /api/admin/products/import`
2. Gateway streams file to `ProductService.ImportDataset`
3. `importer.go` uses excelize to parse both sheets
4. Each row is upserted into `products` table via `UpsertProductByStockCode`

## 5. Environment Variables

| Variable              | Default                        | Used By       |
|-----------------------|--------------------------------|---------------|
| `DB_HOST`             | `localhost`                    | auth, product, order |
| `DB_PORT`             | `5432`                         | auth, product, order |
| `DB_USER`             | `postgres`                     | auth, product, order |
| `DB_PASSWORD`         | `postgres`                     | auth, product, order |
| `AUTH_DB_NAME`        | `auth_db`                      | auth          |
| `PRODUCT_DB_NAME`     | `product_db`                   | product       |
| `ORDER_DB_NAME`       | `order_db`                     | order         |
| `JWT_SECRET`          | `super-secret-jwt-key-change-me` | auth, gateway |
| `AUTH_SERVICE_PORT`   | `50051`                        | auth          |
| `PRODUCT_SERVICE_PORT`| `50052`                        | product       |
| `ORDER_SERVICE_PORT`  | `50053`                        | order         |
| `RANKING_SERVICE_PORT`| `50054`                        | ranking       |
| `API_GATEWAY_PORT`    | `8080`                         | gateway       |
| `AUTH_SERVICE_ADDR`   | `localhost:50051`              | gateway       |
| `PRODUCT_SERVICE_ADDR`| `localhost:50052`              | gateway       |
| `ORDER_SERVICE_ADDR`  | `localhost:50053`              | gateway       |
| `RANKING_SERVICE_ADDR`| `localhost:50054`              | gateway       |

## 6. API Endpoints

### Public (no auth)
| Method | Path                   | Handler                      |
|--------|------------------------|------------------------------|
| POST   | `/api/auth/register`   | `AuthHandler.Register`       |
| POST   | `/api/auth/login`      | `AuthHandler.Login`          |
| GET    | `/api/products`        | `ProductHandler.ListProducts`|
| GET    | `/api/products/:id`    | `ProductHandler.GetProduct`  |

### Authenticated (JWT required)
| Method | Path                   | Handler                      |
|--------|------------------------|------------------------------|
| GET    | `/api/auth/me`         | `AuthHandler.GetCurrentUser` |
| POST   | `/api/orders`          | `OrderHandler.CreateOrder`   |
| GET    | `/api/orders`          | `OrderHandler.ListOrders`    |
| GET    | `/api/orders/:id`      | `OrderHandler.GetOrder`      |
| POST   | `/api/rankings`        | `RankingHandler.GetRankings` |

### Admin (JWT + admin role)
| Method | Path                          | Handler                         |
|--------|-------------------------------|---------------------------------|
| GET    | `/api/admin/users`            | `AuthHandler.ListUsers`         |
| POST   | `/api/admin/products`         | `ProductHandler.CreateProduct`  |
| PUT    | `/api/admin/products/:id`     | `ProductHandler.UpdateProduct`  |
| DELETE | `/api/admin/products/:id`     | `ProductHandler.DeleteProduct`  |
| POST   | `/api/admin/products/import`  | `ProductHandler.ImportDataset`  |
| GET    | `/api/admin/orders`           | `OrderHandler.ListAllOrders`    |
| PUT    | `/api/admin/orders/:id/status`| `OrderHandler.UpdateOrderStatus`|
| POST   | `/api/admin/ranking/train`    | `RankingHandler.TrainModel`     |
| GET    | `/api/admin/ranking/status`   | `RankingHandler.GetModelStatus` |

## 7. Database Schema

### auth_db.users
| Column        | Type           | Notes               |
|---------------|----------------|----------------------|
| id            | SERIAL PK      |                      |
| email         | VARCHAR(255)   | UNIQUE, NOT NULL     |
| password_hash | VARCHAR(255)   | bcrypt hash          |
| name          | VARCHAR(255)   |                      |
| role          | VARCHAR(50)    | "user" or "admin"    |
| created_at    | TIMESTAMP      |                      |
| updated_at    | TIMESTAMP      |                      |

### product_db.products
| Column      | Type           | Notes                |
|-------------|----------------|----------------------|
| id          | SERIAL PK      |                      |
| stock_code  | VARCHAR(50)    | SKU from dataset     |
| description | TEXT           |                      |
| price       | DECIMAL(10,2)  |                      |
| quantity    | INTEGER        |                      |
| category    | VARCHAR(100)   | default "General"    |
| created_at  | TIMESTAMP      |                      |
| updated_at  | TIMESTAMP      |                      |

### product_db.invoices
| Column         | Type           | Notes                   |
|----------------|----------------|-------------------------|
| id             | SERIAL PK      |                         |
| invoice_number | VARCHAR(50)    | From Kaggle dataset     |
| stock_code     | VARCHAR(50)    |                         |
| description    | TEXT           |                         |
| quantity       | INTEGER        |                         |
| invoice_date   | TIMESTAMP      |                         |
| price          | DECIMAL(10,2)  |                         |
| customer_id    | INTEGER        |                         |
| country        | VARCHAR(100)   |                         |

### order_db.orders
| Column     | Type           | Notes                         |
|------------|----------------|-------------------------------|
| id         | SERIAL PK      |                               |
| user_id    | INTEGER        |                               |
| status     | VARCHAR(50)    | pending/confirmed/shipped/... |
| total      | DECIMAL(10,2)  |                               |
| created_at | TIMESTAMP      |                               |
| updated_at | TIMESTAMP      |                               |

### order_db.order_items
| Column      | Type           | Notes                     |
|-------------|----------------|---------------------------|
| id          | SERIAL PK      |                           |
| order_id    | INTEGER FK     | → orders(id) ON DELETE CASCADE |
| product_id  | INTEGER        |                           |
| stock_code  | VARCHAR(50)    | Denormalised              |
| description | TEXT           | Denormalised              |
| quantity    | INTEGER        |                           |
| price       | DECIMAL(10,2)  |                           |

## 8. Key Design Decisions

1. **Database-per-service**: Each microservice owns its database. No cross-service joins.
2. **gRPC for inter-service**: Type-safe, efficient binary protocol. REST only at the gateway boundary.
3. **JWT at gateway only**: Services trust the gateway's `user_id`/`role` extraction.
4. **Denormalised order items**: Product details copied at purchase time so orders remain accurate even if products change.
5. **No ORM**: Raw SQL via `database/sql` for transparency and learning.
6. **Ranking placeholder**: Stub service returns mock scores; ready for future ML integration.

## 9. Running the Project

### Local Development (without containers)
```bash
# 1. Initialise databases (run once)
psql -h localhost -U postgres -f backend/migrations/001_init.sql

# 2. Generate proto stubs
cd backend && make proto

# 3. Start each service (separate terminals)
make run-auth
make run-product
make run-order
make run-ranking
make run-gateway

# 4. Start frontend
cd frontend && npm install && npm start
```

### Docker Compose
```bash
# From project root
docker-compose up --build
# Frontend → http://localhost:3000
# API Gateway → http://localhost:8080
```

### Minikube
```powershell
minikube start
.\k8s\deploy.ps1
minikube service frontend -n generic-store
```
