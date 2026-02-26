// Package main — this file implements the placeholder RankingService.
// All methods return mock data. Replace with actual ML model inference
// when implementing the Learning-to-Rank feature.
//
// Architecture notes for future implementation:
//   - Model loading: Load a trained model (e.g., XGBoost, LightGBM, PyTorch)
//     at service startup and keep it in memory for low-latency inference.
//   - Feature extraction: Extract features from the query, user profile,
//     and candidate products (e.g., text similarity, click history, price).
//   - Scoring: Feed features into the model to get relevance scores.
//   - Sorting: Return products sorted by predicted relevance.
//   - Model updates: Support hot-reloading of new models without downtime.
package main

import (
	"context"
	"log"
	"math"
	"sort"

	pb "generic-store/backend/proto/ranking"
)

// RankingServiceServer implements the gRPC RankingService interface.
// Currently returns mock rankings — replace with ML model inference.
type RankingServiceServer struct {
	// Embedded for forward compatibility
	pb.UnimplementedRankingServiceServer

	// modelLoaded tracks whether a ranking model is active.
	// Currently always false since no real model is loaded.
	modelLoaded bool

	// modelID identifies the currently loaded model (empty if none).
	modelID string
}

// NewRankingServiceServer creates a new placeholder ranking service.
func NewRankingServiceServer() *RankingServiceServer {
	return &RankingServiceServer{
		modelLoaded: false,
		modelID:     "",
	}
}

// GetRankings returns candidate products ordered by predicted relevance.
//
// PLACEHOLDER IMPLEMENTATION:
// Currently generates mock scores using a simple formula based on
// product ID position. In a real implementation, this would:
//  1. Extract features from the query, user, and each candidate product
//  2. Feed features into a trained ML model (e.g., LambdaMART)
//  3. Sort products by predicted relevance scores
//  4. Return the top-K results
func (s *RankingServiceServer) GetRankings(ctx context.Context, req *pb.GetRankingsRequest) (*pb.GetRankingsResponse, error) {
	log.Printf("GetRankings called: query='%s', user_id=%d, candidates=%d",
		req.Query, req.UserId, len(req.ProductIds))

	// Generate mock rankings with decreasing scores
	var ranked []*pb.RankedProduct
	for i, productID := range req.ProductIds {
		// Mock score: exponentially decreasing based on position.
		// This simulates a model that ranks items by some relevance signal.
		// score = 1 / (1 + position), giving values like 1.0, 0.5, 0.33, ...
		score := 1.0 / (1.0 + float64(i))

		// Add some variation based on product ID to make it look realistic
		score += math.Sin(float64(productID)) * 0.1

		ranked = append(ranked, &pb.RankedProduct{
			ProductId: productID,
			Score:     score,
		})
	}

	// Sort by score descending (highest relevance first)
	sort.Slice(ranked, func(i, j int) bool {
		return ranked[i].Score > ranked[j].Score
	})

	// Apply limit if specified
	if req.Limit > 0 && int(req.Limit) < len(ranked) {
		ranked = ranked[:req.Limit]
	}

	return &pb.GetRankingsResponse{Products: ranked}, nil
}

// TrainModel triggers training of a new ranking model.
//
// PLACEHOLDER IMPLEMENTATION:
// Currently returns a success response without doing anything.
// In a real implementation, this would:
//  1. Load training data (click logs, relevance labels) from the dataset_path
//  2. Extract features and build training examples
//  3. Train a model using a framework like XGBoost or PyTorch
//  4. Evaluate the model on a held-out test set
//  5. Save the model and make it available for serving
func (s *RankingServiceServer) TrainModel(ctx context.Context, req *pb.TrainModelRequest) (*pb.TrainModelResponse, error) {
	log.Printf("TrainModel called: model_type='%s', dataset='%s'", req.ModelType, req.DatasetPath)
	log.Println("Note: This is a placeholder. No actual training is performed.")

	// TODO: Implement actual model training here.
	// Suggested approach:
	//   1. Call a Python ML service via gRPC or REST
	//   2. Or use Go ML libraries like golearn or gorgonia
	//   3. Or shell out to a Python training script

	return &pb.TrainModelResponse{
		Success: true,
		Message: "Placeholder: Model training is not yet implemented. This is a stub response.",
		ModelId: "mock-model-v0",
	}, nil
}

// GetModelStatus returns information about the currently loaded ranking model.
//
// PLACEHOLDER IMPLEMENTATION:
// Always reports that no model is loaded. Once real ML integration is added,
// this should return actual model metadata.
func (s *RankingServiceServer) GetModelStatus(ctx context.Context, req *pb.ModelStatusRequest) (*pb.ModelStatusResponse, error) {
	return &pb.ModelStatusResponse{
		ModelLoaded: s.modelLoaded,
		ModelId:     s.modelID,
		ModelType:   "none",
		TrainedAt:   "",
	}, nil
}
