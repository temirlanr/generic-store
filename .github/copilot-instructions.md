# Generic Store — GitHub Copilot Instructions
# This file is read by GitHub Copilot to understand the project context.

# Project: Generic Online Store
# Architecture: Go gRPC microservices backend + React 18 frontend
# Database: PostgreSQL 16 on localhost:5432 (NOT containerised)

# For full architecture details, see ARCHITECTURE.md
# For agent operating instructions, see AGENTS.md

# Key directories:
# - backend/proto/        → gRPC service definitions (.proto files)
# - backend/services/     → Go microservices (auth, product, order, ranking, api-gateway)
# - frontend/src/         → React components and routing
# - k8s/                  → Kubernetes manifests for minikube
# - migrations/           → SQL schema files (run manually against host PostgreSQL)

# Important conventions:
# - Each service owns its database (auth_db, product_db, order_db)
# - Services communicate only via gRPC, never direct DB access
# - API Gateway is the only HTTP-facing service
# - JWT auth handled at gateway level
# - Comprehensive comments required (learning project)
# - No ORM — use database/sql with raw SQL
# - PostgreSQL is on the host, use host.docker.internal in Docker
