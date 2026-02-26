// Package main is the entry point for the Product microservice.
// It initializes the database connection and starts the gRPC server
// that handles product catalog management and dataset imports.
package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"

	_ "github.com/lib/pq" // PostgreSQL driver registration
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "generic-store/backend/proto/product"
)

func main() {
	// --- Load configuration from environment variables ---
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("PRODUCT_DB_NAME", "product_db")
	servicePort := getEnv("PRODUCT_SERVICE_PORT", "50052")

	// --- Connect to PostgreSQL product database ---
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Connected to product database successfully")

	// --- Initialize service layers ---
	repo := NewProductRepository(db)
	productService := NewProductServiceServer(repo)

	// --- Start gRPC server ---
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", servicePort))
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", servicePort, err)
	}

	// Allow receiving large messages (default is 4 MB).
	// The Kaggle dataset .xlsx is ~45 MB, so we set 200 MB as a generous ceiling.
	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(200 * 1024 * 1024), // 200 MB
	)
	pb.RegisterProductServiceServer(grpcServer, productService)
	reflection.Register(grpcServer)

	log.Printf("Product service listening on port %s", servicePort)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}

// getEnv reads an environment variable or returns a default value.
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
