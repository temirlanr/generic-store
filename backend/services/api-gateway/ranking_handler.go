// Package main — this file implements HTTP handlers for the ranking endpoints.
// It translates REST HTTP requests into gRPC calls to the Ranking service.
//
// The ranking service is a placeholder for future Learning-to-Rank (LTR)
// integration. Currently it returns mock rankings.
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"

	pb "generic-store/backend/proto/ranking"
)

// RankingHandler translates HTTP requests into gRPC calls to the Ranking service.
type RankingHandler struct {
	// client is the gRPC client stub for the Ranking service
	client pb.RankingServiceClient
}

// NewRankingHandler creates a RankingHandler with a gRPC connection to the Ranking service.
func NewRankingHandler(conn *grpc.ClientConn) *RankingHandler {
	return &RankingHandler{
		client: pb.NewRankingServiceClient(conn),
	}
}

// GetRankingsRequest is the JSON structure for ranking requests.
type GetRankingsRequest struct {
	Query      string  `json:"query"`       // Search query or context for ranking
	ProductIDs []int64 `json:"product_ids"` // Candidate product IDs to rank
	Limit      int32   `json:"limit"`       // Maximum results to return
}

// GetRankings handles POST /api/rankings
//
// @Summary      Get ranked products
// @Description  Re-ranks candidate products by predicted relevance score for a given query and user (placeholder LTR)
// @Tags         ranking
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      GetRankingsBody  true  "Query, candidate product IDs, and limit"
// @Success      200   {object}  RankingsResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /api/rankings [post]
func (h *RankingHandler) GetRankings(c *gin.Context) {
	// Get the authenticated user's ID for personalized ranking
	userID, _ := c.Get("user_id")

	var req GetRankingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	// Call the Ranking service via gRPC
	resp, err := h.client.GetRankings(c.Request.Context(), &pb.GetRankingsRequest{
		Query:      req.Query,
		UserId:     userID.(int64),
		ProductIds: req.ProductIDs,
		Limit:      req.Limit,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"products": resp.Products})
}

// TrainModel handles POST /api/admin/ranking/train
//
// @Summary      Train ranking model (admin)
// @Description  Initiates training of a new Learning-to-Rank model. Placeholder — does not currently train a real model.
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      TrainModelBody  true  "Model type and training dataset path"
// @Success      200   {object}  TrainModelResp
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /api/admin/ranking/train [post]
func (h *RankingHandler) TrainModel(c *gin.Context) {
	var req pb.TrainModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	resp, err := h.client.TrainModel(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  resp.Success,
		"message":  resp.Message,
		"model_id": resp.ModelId,
	})
}

// GetModelStatus handles GET /api/admin/ranking/status
//
// @Summary      Get ranking model status (admin)
// @Description  Returns information about the currently active Learning-to-Rank model. Requires admin role.
// @Tags         admin
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  ModelStatusResp
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/admin/ranking/status [get]
func (h *RankingHandler) GetModelStatus(c *gin.Context) {
	resp, err := h.client.GetModelStatus(c.Request.Context(), &pb.ModelStatusRequest{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"model_loaded": resp.ModelLoaded,
		"model_id":     resp.ModelId,
		"model_type":   resp.ModelType,
		"trained_at":   resp.TrainedAt,
	})
}
