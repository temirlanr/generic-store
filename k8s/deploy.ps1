# =============================================================
# deploy.ps1 — Deploy Generic Store to minikube
# Prerequisites: minikube running, kubectl configured
# Usage: .\k8s\deploy.ps1
# =============================================================

Write-Host "=== Generic Store — Minikube Deployment ===" -ForegroundColor Cyan

# 1. Point docker CLI to minikube's Docker daemon
Write-Host "`n[1/5] Configuring Docker to use minikube's daemon..." -ForegroundColor Yellow
& minikube -p minikube docker-env --shell powershell | Invoke-Expression

# 2. Build all Docker images inside minikube's Docker
Write-Host "`n[2/5] Building Docker images..." -ForegroundColor Yellow
$root = Split-Path $PSScriptRoot -Parent

docker build -t generic-store/auth-service:latest     -f "$root/backend/services/auth/Dockerfile"        "$root/backend"
docker build -t generic-store/product-service:latest   -f "$root/backend/services/product/Dockerfile"     "$root/backend"
docker build -t generic-store/order-service:latest     -f "$root/backend/services/order/Dockerfile"       "$root/backend"
docker build -t generic-store/ranking-service:latest   -f "$root/backend/services/ranking/Dockerfile"     "$root/backend"
docker build -t generic-store/api-gateway:latest       -f "$root/backend/services/api-gateway/Dockerfile" "$root/backend"
docker build -t generic-store/frontend:latest          "$root/frontend"

# 3. Apply Kubernetes manifests
Write-Host "`n[3/5] Applying Kubernetes manifests..." -ForegroundColor Yellow
kubectl apply -f "$root/k8s/namespace.yaml"
kubectl apply -f "$root/k8s/configmap.yaml"
kubectl apply -f "$root/k8s/secrets.yaml"
kubectl apply -f "$root/k8s/auth-service.yaml"
kubectl apply -f "$root/k8s/product-service.yaml"
kubectl apply -f "$root/k8s/order-service.yaml"
kubectl apply -f "$root/k8s/ranking-service.yaml"
kubectl apply -f "$root/k8s/api-gateway.yaml"
kubectl apply -f "$root/k8s/frontend.yaml"

# 4. Wait for rollouts
Write-Host "`n[4/5] Waiting for deployments to be ready..." -ForegroundColor Yellow
kubectl rollout status deployment/auth-service    -n generic-store --timeout=120s
kubectl rollout status deployment/product-service -n generic-store --timeout=120s
kubectl rollout status deployment/order-service   -n generic-store --timeout=120s
kubectl rollout status deployment/ranking-service -n generic-store --timeout=120s
kubectl rollout status deployment/api-gateway     -n generic-store --timeout=120s
kubectl rollout status deployment/frontend        -n generic-store --timeout=120s

# 5. Show access URLs
Write-Host "`n[5/5] Deployment complete!" -ForegroundColor Green
Write-Host "Pod status:" -ForegroundColor Cyan
kubectl get pods -n generic-store

Write-Host "`nService URLs:" -ForegroundColor Cyan
minikube service list -n generic-store

Write-Host "`nTo open the frontend in your browser, run:" -ForegroundColor Yellow
Write-Host "  minikube service frontend -n generic-store" -ForegroundColor White
Write-Host "To open the API Gateway, run:" -ForegroundColor Yellow
Write-Host "  minikube service api-gateway -n generic-store" -ForegroundColor White
