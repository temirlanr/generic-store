# =============================================================
# Dockerfile for the Auth microservice
# Multi-stage build: compile Go binary, then copy into minimal image
# =============================================================

# --- Stage 1: Build ---
FROM golang:1.24-alpine AS builder

# Install git (needed for go mod download of private/git deps)
RUN apk add --no-cache git

WORKDIR /app

# Copy go.mod and go.sum first for layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire backend source (proto stubs, shared code, service code)
COPY . .

# Build the auth service binary (CGO disabled for static binary)
RUN CGO_ENABLED=0 GOOS=linux go build -o /auth-service ./services/auth

# --- Stage 2: Run ---
FROM alpine:3.20

# Add ca-certificates for TLS and tzdata for timezone support
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /auth-service .

# gRPC port (default 50051)
EXPOSE 50051

# Run the compiled binary
ENTRYPOINT ["./auth-service"]
