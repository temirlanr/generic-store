// Package main — this file implements JWT authentication middleware
// for the API Gateway. It validates JWT tokens and enforces
// role-based access control (RBAC).
//
// Two middleware functions are provided:
//   - Authenticate(): validates the JWT token and extracts user info
//   - RequireAdmin(): checks that the authenticated user has the "admin" role
package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware provides JWT validation and role checking middleware.
type AuthMiddleware struct {
	// jwtSecret is the shared secret key used to validate JWT signatures.
	// Must match the secret used by the Auth service when signing tokens.
	jwtSecret []byte
}

// NewAuthMiddleware creates middleware with the given JWT secret.
func NewAuthMiddleware(secret string) *AuthMiddleware {
	return &AuthMiddleware{jwtSecret: []byte(secret)}
}

// Authenticate returns a Gin middleware handler that:
//  1. Extracts the JWT token from the Authorization header
//  2. Validates the token's signature and expiration
//  3. Extracts user_id, email, and role from the token claims
//  4. Stores the user info in the Gin context for downstream handlers
//
// If the token is missing or invalid, the request is rejected with 401 Unauthorized.
func (m *AuthMiddleware) Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header value
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// No token provided — reject the request
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort() // Stop processing further middleware/handlers
			return
		}

		// The Authorization header format is: "Bearer <token>"
		// Split to extract just the token part
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header must be in format: Bearer <token>"})
			c.Abort()
			return
		}
		tokenString := parts[1]

		// Parse and validate the JWT token.
		// jwt.Parse checks:
		//   - The token format is valid
		//   - The signature matches our secret key
		//   - The token has not expired (exp claim)
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Verify the signing algorithm matches what we expect (HMAC).
			// This prevents algorithm-switching attacks.
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return m.jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Extract claims (payload data) from the validated token
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

		// Store user information in the Gin context.
		// Downstream handlers can access these with c.GetInt64("user_id"), etc.
		// The type assertions convert JSON number types to Go types.
		c.Set("user_id", int64(claims["user_id"].(float64)))
		c.Set("email", claims["email"].(string))
		c.Set("role", claims["role"].(string))

		// Token is valid — continue to the next handler
		c.Next()
	}
}

// RequireAdmin returns a Gin middleware handler that checks the
// authenticated user has the "admin" role.
// This must be used AFTER Authenticate() in the middleware chain,
// because it reads the role from the Gin context.
//
// If the user is not an admin, the request is rejected with 403 Forbidden.
func (m *AuthMiddleware) RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the role that was set by the Authenticate middleware
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Role information not found"})
			c.Abort()
			return
		}

		// Check if the role is "admin"
		if role.(string) != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			c.Abort()
			return
		}

		// User is an admin — continue to the handler
		c.Next()
	}
}
