# Makefile for the Generic Store backend
# This file provides convenient commands for building, running, and managing the project

# -------------------------------------------------------------------
# Proto generation: compiles .proto files into Go gRPC stubs
# Requires: protoc, protoc-gen-go, protoc-gen-go-grpc
# Install them with:
#   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
#   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
# -------------------------------------------------------------------
.PHONY: proto
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/auth/auth.proto
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/product/product.proto
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/order/order.proto
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/ranking/ranking.proto

# -------------------------------------------------------------------
# Build: compiles all microservice binaries
# -------------------------------------------------------------------
.PHONY: build
build:
	go build -o bin/api-gateway ./services/api-gateway
	go build -o bin/auth-service ./services/auth
	go build -o bin/product-service ./services/product
	go build -o bin/order-service ./services/order
	go build -o bin/ranking-service ./services/ranking

# -------------------------------------------------------------------
# Run individual services (for development)
# -------------------------------------------------------------------
.PHONY: run-gateway run-auth run-product run-order run-ranking

run-gateway:
	go run ./services/api-gateway

run-auth:
	go run ./services/auth

run-product:
	go run ./services/product

run-order:
	go run ./services/order

run-ranking:
	go run ./services/ranking

# -------------------------------------------------------------------
# Database: initialize PostgreSQL databases and tables
# -------------------------------------------------------------------
.PHONY: db-init
db-init:
	psql -h localhost -U postgres -f migrations/001_init.sql

# -------------------------------------------------------------------
# Tidy: download and clean up Go module dependencies
# -------------------------------------------------------------------
.PHONY: tidy
tidy:
	go mod tidy

# -------------------------------------------------------------------
# Clean: remove build artifacts
# -------------------------------------------------------------------
.PHONY: clean
clean:
	rm -rf bin/
