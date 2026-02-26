// Package main — this file implements the gRPC AuthService interface.
// It contains the business logic for user authentication, registration,
// token management, and user queries.
package main

import (
	"context"
	"fmt"
	"time"

	// jwt is used for creating and validating JSON Web Tokens
	"github.com/golang-jwt/jwt/v5"
	// bcrypt provides password hashing for secure credential storage
	"golang.org/x/crypto/bcrypt"
	// gRPC status codes for returning proper error responses
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	// Generated protobuf types and service interface
	pb "generic-store/backend/proto/auth"
)

// AuthServiceServer implements the gRPC AuthService interface.
// It holds references to the data repository and JWT configuration.
type AuthServiceServer struct {
	// UnimplementedAuthServiceServer is embedded for forward compatibility.
	// If new RPC methods are added to the proto, this ensures the service
	// still compiles without immediately implementing them.
	pb.UnimplementedAuthServiceServer

	// repo is the data access layer for user operations
	repo *AuthRepository

	// jwtSecret is the key used to sign and verify JWT tokens
	jwtSecret []byte
}

// NewAuthServiceServer constructs an AuthServiceServer with the
// given repository and JWT secret string.
func NewAuthServiceServer(repo *AuthRepository, jwtSecret string) *AuthServiceServer {
	return &AuthServiceServer{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
	}
}

// Register creates a new user account.
// Steps:
//  1. Hash the plain-text password with bcrypt
//  2. Store the user in the database
//  3. Generate a JWT token for immediate login
//  4. Return the user profile and token
func (s *AuthServiceServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	// Validate required fields
	if req.Email == "" || req.Password == "" || req.Name == "" {
		return nil, status.Errorf(codes.InvalidArgument, "email, password, and name are required")
	}

	// Hash the password using bcrypt with the default cost factor (10).
	// bcrypt automatically generates a random salt and includes it in the hash.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to hash password: %v", err)
	}

	// Persist the new user in the database.
	// New users always get the "user" role; admins are created manually or via seeding.
	user, err := s.repo.CreateUser(ctx, req.Email, string(hashedPassword), req.Name, "user")
	if err != nil {
		return nil, status.Errorf(codes.AlreadyExists, "could not create user (email may already exist): %v", err)
	}

	// Generate a JWT so the user is immediately logged in after registration
	token, err := s.generateToken(user)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to generate token: %v", err)
	}

	return &pb.RegisterResponse{
		User:  user,
		Token: token,
	}, nil
}

// Login authenticates a user with email and password.
// Steps:
//  1. Look up the user by email
//  2. Compare the provided password against the stored bcrypt hash
//  3. Generate and return a JWT token
func (s *AuthServiceServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	// Validate required fields
	if req.Email == "" || req.Password == "" {
		return nil, status.Errorf(codes.InvalidArgument, "email and password are required")
	}

	// Fetch the user and their password hash from the database
	user, passwordHash, err := s.repo.FindUserByEmail(ctx, req.Email)
	if err != nil {
		// Return a generic error to avoid revealing whether the email exists
		return nil, status.Errorf(codes.Unauthenticated, "invalid email or password")
	}

	// Compare the provided password with the stored bcrypt hash.
	// bcrypt.CompareHashAndPassword handles salt extraction automatically.
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid email or password")
	}

	// Credentials are valid — generate a JWT token
	token, err := s.generateToken(user)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to generate token: %v", err)
	}

	return &pb.LoginResponse{
		User:  user,
		Token: token,
	}, nil
}

// ValidateToken verifies a JWT token and returns the encoded user info.
// This is called by the API Gateway middleware to authenticate requests.
func (s *AuthServiceServer) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	// Parse and validate the JWT token using our secret key.
	// jwt.Parse checks the signature and expiration automatically.
	token, err := jwt.Parse(req.Token, func(token *jwt.Token) (interface{}, error) {
		// Verify the signing method is HMAC (what we use to sign tokens)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})

	if err != nil || !token.Valid {
		// Token is invalid or expired
		return &pb.ValidateTokenResponse{Valid: false}, nil
	}

	// Extract custom claims (user_id, role) from the token payload
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return &pb.ValidateTokenResponse{Valid: false}, nil
	}

	// Convert the user_id claim from float64 (JSON default) to int64
	userID := int64(claims["user_id"].(float64))
	role := claims["role"].(string)

	return &pb.ValidateTokenResponse{
		Valid:  true,
		UserId: userID,
		Role:   role,
	}, nil
}

// GetUser retrieves a user profile by their ID.
func (s *AuthServiceServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	// Look up the user in the database
	user, err := s.repo.FindUserByID(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found: %v", err)
	}

	return &pb.GetUserResponse{User: user}, nil
}

// ListUsers returns a paginated list of all registered users.
// This endpoint should only be called for admin users
// (authorization is enforced at the API Gateway level).
func (s *AuthServiceServer) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	// Apply default pagination values if not specified
	page := req.Page
	limit := req.Limit
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}

	// Calculate the SQL OFFSET from page and limit
	offset := (page - 1) * limit

	// Fetch users and total count from the database
	users, total, err := s.repo.ListUsers(ctx, int(limit), int(offset))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list users: %v", err)
	}

	return &pb.ListUsersResponse{
		Users: users,
		Total: int32(total),
	}, nil
}

// generateToken creates a signed JWT token containing the user's ID,
// email, and role. The token expires after 24 hours.
func (s *AuthServiceServer) generateToken(user *pb.User) (string, error) {
	// Define the token claims (payload data)
	claims := jwt.MapClaims{
		"user_id": user.Id,                               // User's unique ID
		"email":   user.Email,                            // User's email
		"role":    user.Role,                             // User's role (user/admin)
		"exp":     time.Now().Add(24 * time.Hour).Unix(), // Expiration: 24 hours from now
		"iat":     time.Now().Unix(),                     // Issued-at: current time
	}

	// Create a new token with HMAC-SHA256 signing method
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign the token with our secret key and return the string
	return token.SignedString(s.jwtSecret)
}
