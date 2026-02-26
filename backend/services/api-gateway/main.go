// Package main is the entry point for the API Gateway.
// The gateway serves as the single entry point for the frontend,
// exposing REST HTTP endpoints that translate to gRPC calls
// to the backend microservices.
//
// Architecture:
//
//	Frontend (React) → HTTP REST → API Gateway → gRPC → Microservices
//
// The gateway handles:
//   - HTTP routing (using Gin framework)
//   - JWT authentication middleware
//   - Role-based access control
//   - Request/response translation between REST and gRPC
//   - CORS configuration for the React frontend

// @title           Generic Store API
// @version         1.0
// @description     Generic Online Store REST API backed by Go gRPC microservices.
// @description     To test authenticated endpoints: call POST /api/auth/login, copy the token, then click the Authorize button and enter: Bearer <token>

// @host
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in                         header
// @name                       Authorization
// @description                JWT bearer token. Format: "Bearer <token>"

package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	// Import generated swagger docs (created by running: swag init)
	_ "generic-store/backend/services/api-gateway/docs"
)

func main() {
	// --- Load configuration ---
	port := getEnv("API_GATEWAY_PORT", "8080")
	authAddr := getEnv("AUTH_SERVICE_ADDR", "localhost:50051")
	productAddr := getEnv("PRODUCT_SERVICE_ADDR", "localhost:50052")
	orderAddr := getEnv("ORDER_SERVICE_ADDR", "localhost:50053")
	rankingAddr := getEnv("RANKING_SERVICE_ADDR", "localhost:50054")
	jwtSecret := getEnv("JWT_SECRET", "super-secret-jwt-key-change-me")

	// --- Establish gRPC connections to backend services ---
	// grpc.Dial creates a client connection. We use insecure credentials
	// for local development. In production, use TLS certificates.

	// Connect to the Auth service
	authConn, err := grpc.Dial(authAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to auth service at %s: %v", authAddr, err)
	}
	defer authConn.Close()
	log.Printf("Connected to auth service at %s", authAddr)

	// Connect to the Product service
	// grpc.MaxCallSendMsgSize raises the per-call outbound limit from 4 MB so
	// that large .xlsx file bytes can be streamed to the product service.
	productConn, err := grpc.Dial(productAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.MaxCallSendMsgSize(200*1024*1024)),
	)
	if err != nil {
		log.Fatalf("Failed to connect to product service at %s: %v", productAddr, err)
	}
	defer productConn.Close()
	log.Printf("Connected to product service at %s", productAddr)

	// Connect to the Order service
	orderConn, err := grpc.Dial(orderAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to order service at %s: %v", orderAddr, err)
	}
	defer orderConn.Close()
	log.Printf("Connected to order service at %s", orderAddr)

	// Connect to the Ranking service
	rankingConn, err := grpc.Dial(rankingAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to ranking service at %s: %v", rankingAddr, err)
	}
	defer rankingConn.Close()
	log.Printf("Connected to ranking service at %s", rankingAddr)

	// --- Create handler instances ---
	// Each handler wraps a gRPC client and exposes HTTP endpoints
	authHandler := NewAuthHandler(authConn)
	productHandler := NewProductHandler(productConn)
	orderHandler := NewOrderHandler(orderConn)
	rankingHandler := NewRankingHandler(rankingConn)

	// --- Create the authentication middleware ---
	authMiddleware := NewAuthMiddleware(jwtSecret)

	// --- Set up the Gin HTTP router ---
	// gin.Default() includes Logger and Recovery middleware by default
	router := gin.Default()

	// --- Configure CORS ---
	// Allow the React frontend (running on port 3000) to make requests
	router.Use(corsMiddleware())

	// --- Swagger UI ---
	// Available at http://localhost:8080/swagger/index.html
	// Generated from code annotations by running: cd backend && swag init -g services/api-gateway/main.go -d services/api-gateway -o services/api-gateway/docs
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// --- Public routes (no authentication required) ---
	// These endpoints are accessible without a JWT token
	public := router.Group("/api")
	{
		// Authentication endpoints
		public.POST("/auth/register", authHandler.Register) // Create a new account
		public.POST("/auth/login", authHandler.Login)       // Login and get a JWT token

		// Public product browsing
		public.GET("/products", productHandler.ListProducts)   // Browse product catalog
		public.GET("/products/:id", productHandler.GetProduct) // View a single product
	}

	// --- Authenticated routes (JWT required) ---
	// These endpoints require a valid JWT token in the Authorization header
	authenticated := router.Group("/api")
	authenticated.Use(authMiddleware.Authenticate()) // Apply JWT validation middleware
	{
		// User profile
		authenticated.GET("/auth/me", authHandler.GetCurrentUser) // Get current user info

		// Order management (users can manage their own orders)
		authenticated.POST("/orders", orderHandler.CreateOrder) // Place a new order
		authenticated.GET("/orders", orderHandler.ListOrders)   // List own orders
		authenticated.GET("/orders/:id", orderHandler.GetOrder) // View a specific order

		// Ranking (search with ML re-ranking)
		authenticated.POST("/rankings", rankingHandler.GetRankings) // Get ranked product results
	}

	// --- Admin-only routes (JWT + admin role required) ---
	// These endpoints require an admin JWT token
	admin := router.Group("/api/admin")
	admin.Use(authMiddleware.Authenticate()) // First validate JWT
	admin.Use(authMiddleware.RequireAdmin()) // Then check admin role
	{
		// User management
		admin.GET("/users", authHandler.ListUsers) // List all users

		// Product management
		admin.POST("/products", productHandler.CreateProduct)        // Add a product
		admin.PUT("/products/:id", productHandler.UpdateProduct)     // Edit a product
		admin.DELETE("/products/:id", productHandler.DeleteProduct)  // Remove a product
		admin.POST("/products/import", productHandler.ImportDataset) // Import dataset

		// Order management
		admin.GET("/orders", orderHandler.ListAllOrders)                // View all orders
		admin.PUT("/orders/:id/status", orderHandler.UpdateOrderStatus) // Change order status

		// Ranking model management
		admin.POST("/ranking/train", rankingHandler.TrainModel)     // Train a new model
		admin.GET("/ranking/status", rankingHandler.GetModelStatus) // Check model status
	}

	// --- Start the HTTP server ---
	log.Printf("API Gateway listening on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start API Gateway: %v", err)
	}
}

// corsMiddleware sets up Cross-Origin Resource Sharing headers.
// This allows the React frontend (on a different port) to make
// requests to this API server.
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Allow requests from the React dev server
		c.Header("Access-Control-Allow-Origin", "*")
		// Allowed HTTP methods
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		// Allowed request headers (Authorization is needed for JWT)
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		// Allow the browser to read these response headers
		c.Header("Access-Control-Expose-Headers", "Content-Length")
		// Cache preflight responses for 12 hours
		c.Header("Access-Control-Max-Age", "43200")

		// Handle preflight OPTIONS requests immediately
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		// Continue to the actual handler
		c.Next()
	}
}

// getEnv reads an environment variable or returns a default value.
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
