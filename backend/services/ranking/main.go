// Package main is the entry point for the Ranking microservice.
// This is a PLACEHOLDER service for future Learning-to-Rank (LTR) integration.
//
// Learning-to-Rank is a machine learning technique used in search engines
// and recommendation systems. It learns to order items by relevance
// using features like user behavior, item attributes, and query characteristics.
//
// Future implementation ideas:
//   - LambdaMART: gradient-boosted tree model for ranking
//   - RankNet: neural network-based pairwise ranking
//   - Click-through rate prediction models
//   - Personalized re-ranking based on user history
package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "generic-store/backend/proto/ranking"
)

func main() {
	// --- Load configuration ---
	servicePort := getEnv("RANKING_SERVICE_PORT", "50054")

	// --- Start gRPC server ---
	// Note: This service doesn't need a database connection yet.
	// When ML models are integrated, you may add model storage
	// or a feature store connection here.
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", servicePort))
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", servicePort, err)
	}

	grpcServer := grpc.NewServer()

	// Create and register the ranking service
	rankingService := NewRankingServiceServer()
	pb.RegisterRankingServiceServer(grpcServer, rankingService)
	reflection.Register(grpcServer)

	log.Printf("Ranking service (placeholder) listening on port %s", servicePort)
	log.Println("Note: This service returns mock rankings. Integrate ML models for real ranking.")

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
