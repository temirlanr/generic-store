// Package main is the entry point for the Order microservice.
// It initializes the database connection and starts the gRPC server
// that manages customer purchase orders.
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

	pb "generic-store/backend/proto/order"
)

func main() {
	// --- Load configuration from environment variables ---
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("ORDER_DB_NAME", "order_db")
	servicePort := getEnv("ORDER_SERVICE_PORT", "50053")

	// --- Connect to PostgreSQL order database ---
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
	log.Println("Connected to order database successfully")

	// --- Initialize service layers ---
	repo := NewOrderRepository(db)
	orderService := NewOrderServiceServer(repo)

	// --- Start gRPC server ---
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", servicePort))
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", servicePort, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterOrderServiceServer(grpcServer, orderService)
	reflection.Register(grpcServer)

	log.Printf("Order service listening on port %s", servicePort)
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
