// Package main — this file implements HTTP handlers for authentication endpoints.
// Each handler receives an HTTP request from Gin, translates it into a
// gRPC request, calls the Auth service, and returns the gRPC response as JSON.
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"

	pb "generic-store/backend/proto/auth"
)

// AuthHandler translates HTTP requests into gRPC calls to the Auth service.
type AuthHandler struct {
	// client is the gRPC client stub for the Auth service.
	// It is generated from auth.proto and provides type-safe RPC methods.
	client pb.AuthServiceClient
}

// NewAuthHandler creates an AuthHandler with a gRPC connection to the Auth service.
func NewAuthHandler(conn *grpc.ClientConn) *AuthHandler {
	return &AuthHandler{
		// NewAuthServiceClient creates a gRPC client from the connection
		client: pb.NewAuthServiceClient(conn),
	}
}

// Register handles POST /api/auth/register
//
// @Summary      Register a new account
// @Description  Creates a user account and returns a JWT token for immediate access
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      RegisterBody  true  "Registration details"
// @Success      201   {object}  AuthResponse
// @Failure      400   {object}  ErrorResponse
// @Router       /api/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	// Parse the JSON request body into a RegisterRequest protobuf message.
	// Gin's ShouldBindJSON handles deserialization and validation.
	var req pb.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	// Call the Auth service via gRPC
	resp, err := h.client.Register(c.Request.Context(), &req)
	if err != nil {
		// Extract the gRPC error message for the HTTP response
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Return the user and token as JSON
	c.JSON(http.StatusCreated, gin.H{
		"user":  resp.User,
		"token": resp.Token,
	})
}

// Login handles POST /api/auth/login
//
// @Summary      Login
// @Description  Authenticates a user with email and password, returns a JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      LoginBody  true  "Login credentials"
// @Success      200   {object}  AuthResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Router       /api/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req pb.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	// Call the Auth service to verify credentials
	resp, err := h.client.Login(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user":  resp.User,
		"token": resp.Token,
	})
}

// GetCurrentUser handles GET /api/auth/me
//
// @Summary      Get current user
// @Description  Returns the profile of the currently authenticated user (from the JWT token)
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  MeResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/auth/me [get]
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	// The user_id was extracted from the JWT token by the auth middleware
	// and stored in the Gin context
	userID, _ := c.Get("user_id")

	// Call the Auth service to get full user details
	resp, err := h.client.GetUser(c.Request.Context(), &pb.GetUserRequest{
		UserId: userID.(int64),
	})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": resp.User})
}

// ListUsers handles GET /api/admin/users
//
// @Summary      List all users (admin)
// @Description  Returns a paginated list of all registered users. Requires admin role.
// @Tags         admin
// @Produce      json
// @Security     BearerAuth
// @Param        page   query     int  false  "Page number"  default(1)
// @Param        limit  query     int  false  "Items per page" default(20)
// @Success      200    {object}  UserListResponse
// @Failure      401    {object}  ErrorResponse
// @Failure      403    {object}  ErrorResponse
// @Failure      500    {object}  ErrorResponse
// @Router       /api/admin/users [get]
func (h *AuthHandler) ListUsers(c *gin.Context) {
	// Parse pagination query parameters with defaults
	page := parseInt32(c.DefaultQuery("page", "1"))
	limit := parseInt32(c.DefaultQuery("limit", "20"))

	resp, err := h.client.ListUsers(c.Request.Context(), &pb.ListUsersRequest{
		Page:  page,
		Limit: limit,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users": resp.Users,
		"total": resp.Total,
	})
}

// parseInt32 is a helper that converts a string to int32.
// Returns 0 if the string is not a valid integer.
func parseInt32(s string) int32 {
	var result int32
	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			result = result*10 + int32(ch-'0')
		}
	}
	return result
}
