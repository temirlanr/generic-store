# =============================================================
# Dockerfile for the API Gateway
# Multi-stage build: compile Go binary, then copy into minimal image
# =============================================================

# --- Stage 1: Build ---
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the API Gateway binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /api-gateway ./services/api-gateway

# --- Stage 2: Run ---
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /api-gateway .

# HTTP port (default 8080)
EXPOSE 8080

ENTRYPOINT ["./api-gateway"]
