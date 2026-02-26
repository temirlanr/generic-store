# =============================================================
# Dockerfile for the Ranking microservice (LTR placeholder)
# Multi-stage build: compile Go binary, then copy into minimal image
# =============================================================

# --- Stage 1: Build ---
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the ranking service binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /ranking-service ./services/ranking

# --- Stage 2: Run ---
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /ranking-service .

# gRPC port (default 50054)
EXPOSE 50054

ENTRYPOINT ["./ranking-service"]
