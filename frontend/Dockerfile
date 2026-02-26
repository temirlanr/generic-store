# =============================================================
# Dockerfile for the React frontend
# Multi-stage build: build static assets, then serve with nginx
# =============================================================

# --- Stage 1: Build ---
FROM node:20-alpine AS builder

WORKDIR /app

# Copy package files first for layer caching
COPY package.json ./

# Install dependencies
RUN npm install

# Copy source code
COPY . .

# Build the production React app
# REACT_APP_API_URL controls the API Gateway base URL at build time
ARG REACT_APP_API_URL=http://localhost:8080
ENV REACT_APP_API_URL=$REACT_APP_API_URL

RUN npm run build

# --- Stage 2: Serve with nginx ---
FROM nginx:1.27-alpine

# Copy custom nginx config that proxies /api → api-gateway
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Copy the built React app into nginx's html directory
COPY --from=builder /app/build /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
