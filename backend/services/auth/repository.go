// Package main — this file implements the data access layer (repository)
// for the Auth service. It handles all direct database operations
// for user accounts using raw SQL queries.
package main

import (
	"context"
	"database/sql"

	// Generated protobuf User type
	pb "generic-store/backend/proto/auth"
)

// AuthRepository provides methods to interact with the users table
// in the auth_db PostgreSQL database.
type AuthRepository struct {
	// db holds the database connection pool.
	// sql.DB manages a pool of connections and is safe for concurrent use.
	db *sql.DB
}

// NewAuthRepository creates a new AuthRepository with the given database connection.
func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

// CreateUser inserts a new user record into the database.
// Parameters:
//   - email: unique email address for login
//   - passwordHash: bcrypt-hashed password string
//   - name: display name
//   - role: "user" or "admin"
//
// Returns the created User protobuf message or an error.
func (r *AuthRepository) CreateUser(ctx context.Context, email, passwordHash, name, role string) (*pb.User, error) {
	// SQL INSERT with RETURNING clause to get the new row's ID and timestamp
	// in a single round-trip to the database (PostgreSQL feature).
	query := `
		INSERT INTO users (email, password_hash, name, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id, email, name, role, created_at
	`

	// user will hold the returned values
	user := &pb.User{}
	var createdAt string

	// QueryRowContext executes the query and scans the returned row.
	// $1, $2, etc. are PostgreSQL parameterized placeholders that prevent SQL injection.
	err := r.db.QueryRowContext(ctx, query, email, passwordHash, name, role).Scan(
		&user.Id,
		&user.Email,
		&user.Name,
		&user.Role,
		&createdAt,
	)
	if err != nil {
		return nil, err
	}

	// Set the created_at field as a string (ISO format from PostgreSQL)
	user.CreatedAt = createdAt
	return user, nil
}

// FindUserByEmail looks up a user by their email address.
// Returns both the User protobuf and the password hash (for authentication).
// The password hash is returned separately because it should never be
// included in the User response sent to clients.
func (r *AuthRepository) FindUserByEmail(ctx context.Context, email string) (*pb.User, string, error) {
	query := `
		SELECT id, email, password_hash, name, role, created_at
		FROM users
		WHERE email = $1
	`

	user := &pb.User{}
	var passwordHash string
	var createdAt string

	// QueryRowContext returns at most one row. If no user is found,
	// Scan will return sql.ErrNoRows.
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.Id,
		&user.Email,
		&passwordHash,
		&user.Name,
		&user.Role,
		&createdAt,
	)
	if err != nil {
		return nil, "", err
	}

	user.CreatedAt = createdAt
	return user, passwordHash, nil
}

// FindUserByID retrieves a user by their unique integer ID.
// Used for fetching user profiles.
func (r *AuthRepository) FindUserByID(ctx context.Context, userID int64) (*pb.User, error) {
	query := `
		SELECT id, email, name, role, created_at
		FROM users
		WHERE id = $1
	`

	user := &pb.User{}
	var createdAt string

	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&user.Id,
		&user.Email,
		&user.Name,
		&user.Role,
		&createdAt,
	)
	if err != nil {
		return nil, err
	}

	user.CreatedAt = createdAt
	return user, nil
}

// ListUsers fetches a paginated list of all users in the system.
// Parameters:
//   - limit: maximum number of users to return
//   - offset: number of users to skip (for pagination)
//
// Returns a slice of User protobuf messages and the total user count.
func (r *AuthRepository) ListUsers(ctx context.Context, limit, offset int) ([]*pb.User, int, error) {
	// First, get the total number of users for pagination info
	var total int
	countQuery := `SELECT COUNT(*) FROM users`
	if err := r.db.QueryRowContext(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Then fetch the requested page of users, ordered by creation time
	query := `
		SELECT id, email, name, role, created_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	// Query returns multiple rows, so we use QueryContext instead of QueryRowContext
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	// defer rows.Close() ensures the result set is released back to the pool
	// even if an error occurs during iteration
	defer rows.Close()

	// Iterate over each row and build User protobuf messages
	var users []*pb.User
	for rows.Next() {
		user := &pb.User{}
		var createdAt string
		if err := rows.Scan(&user.Id, &user.Email, &user.Name, &user.Role, &createdAt); err != nil {
			return nil, 0, err
		}
		user.CreatedAt = createdAt
		users = append(users, user)
	}

	// Check for any errors that occurred during row iteration
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return users, total, nil
}
