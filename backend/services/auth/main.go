// Package main is the entry point for the Auth microservice.
// It initializes the database connection, runs migrations,
// and starts the gRPC server on the configured port.
package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"

	// PostgreSQL driver — the underscore import registers the driver
	// without directly using the package in code
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	// Import the generated protobuf package for the auth service
	pb "generic-store/backend/proto/auth"
)

func main() {
	// --- Load configuration from environment variables ---
	// These default values work for local development
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("AUTH_DB_NAME", "auth_db")
	servicePort := getEnv("AUTH_SERVICE_PORT", "50051")
	jwtSecret := getEnv("JWT_SECRET", "super-secret-jwt-key-change-me")

	// --- Connect to PostgreSQL ---
	// Build the connection string (DSN) for the auth database
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName,
	)

	// Open a database connection pool
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close() // Ensure the connection is closed when main() exits

	// Verify the connection is actually working
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Connected to auth database successfully")

	// --- Initialize service layers ---
	// Repository handles all database operations
	repo := NewAuthRepository(db)

	// Service implements the gRPC interface and contains business logic
	authService := NewAuthServiceServer(repo, jwtSecret)

	// --- Start gRPC server ---
	// Listen on the configured port for incoming gRPC connections
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", servicePort))
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", servicePort, err)
	}

	// Create a new gRPC server instance
	grpcServer := grpc.NewServer()

	// Register our auth service implementation with the gRPC server
	pb.RegisterAuthServiceServer(grpcServer, authService)

	// Enable gRPC reflection for debugging tools like grpcurl
	reflection.Register(grpcServer)

	log.Printf("Auth service listening on port %s", servicePort)

	// Start serving requests (this blocks until the server is stopped)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}

// getEnv reads an environment variable or returns a default value.
// This is a helper to simplify configuration loading.
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
