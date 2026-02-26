// Package main — this file implements the data access layer (repository)
// for the Product service. It handles all database operations for
// products and raw invoice records.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	pb "generic-store/backend/proto/product"
)

// ProductRepository provides methods to interact with the products
// and invoices tables in the product_db PostgreSQL database.
type ProductRepository struct {
	db *sql.DB // Database connection pool
}

// NewProductRepository creates a ProductRepository with the given database connection.
func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// CreateProduct inserts a new product into the products table.
// Returns the created Product protobuf message with the assigned ID.
func (r *ProductRepository) CreateProduct(ctx context.Context, stockCode, description string, price float64, quantity int, category string) (*pb.Product, error) {
	// Default category if not specified
	if category == "" {
		category = "General"
	}

	query := `
		INSERT INTO products (stock_code, description, price, quantity, category)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, stock_code, description, price, quantity, category, created_at, updated_at
	`

	product := &pb.Product{}
	var createdAt, updatedAt string

	err := r.db.QueryRowContext(ctx, query, stockCode, description, price, quantity, category).Scan(
		&product.Id,
		&product.StockCode,
		&product.Description,
		&product.Price,
		&product.Quantity,
		&product.Category,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return nil, err
	}

	product.CreatedAt = createdAt
	product.UpdatedAt = updatedAt
	return product, nil
}

// GetProductByID fetches a single product by its primary key.
func (r *ProductRepository) GetProductByID(ctx context.Context, id int64) (*pb.Product, error) {
	query := `
		SELECT id, stock_code, description, price, quantity, category, created_at, updated_at
		FROM products
		WHERE id = $1
	`

	product := &pb.Product{}
	var createdAt, updatedAt string

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&product.Id,
		&product.StockCode,
		&product.Description,
		&product.Price,
		&product.Quantity,
		&product.Category,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return nil, err
	}

	product.CreatedAt = createdAt
	product.UpdatedAt = updatedAt
	return product, nil
}

// ListProducts retrieves a paginated list of products with optional
// text search and category filtering.
// Parameters:
//   - limit: max products per page
//   - offset: number of products to skip
//   - search: optional text to match against description
//   - category: optional exact category match
func (r *ProductRepository) ListProducts(ctx context.Context, limit, offset int, search, category string) ([]*pb.Product, int, error) {
	// Build the WHERE clause dynamically based on provided filters.
	// Using a slice of conditions and parameters prevents SQL injection
	// while allowing flexible filter combinations.
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1 // PostgreSQL parameter index ($1, $2, ...)

	// Add search filter: case-insensitive LIKE match on description
	if search != "" {
		conditions = append(conditions, fmt.Sprintf("LOWER(description) LIKE LOWER($%d)", argIndex))
		args = append(args, "%"+search+"%")
		argIndex++
	}

	// Add category filter: exact match
	if category != "" {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIndex))
		args = append(args, category)
		argIndex++
	}

	// Build the WHERE clause string
	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total matching products for pagination metadata
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM products %s", whereClause)
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Fetch the actual products for the current page
	query := fmt.Sprintf(`
		SELECT id, stock_code, description, price, quantity, category, created_at, updated_at
		FROM products
		%s
		ORDER BY id ASC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	// Append pagination parameters
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	// Scan each row into a Product protobuf message
	var products []*pb.Product
	for rows.Next() {
		product := &pb.Product{}
		var createdAt, updatedAt string
		if err := rows.Scan(
			&product.Id,
			&product.StockCode,
			&product.Description,
			&product.Price,
			&product.Quantity,
			&product.Category,
			&createdAt,
			&updatedAt,
		); err != nil {
			return nil, 0, err
		}
		product.CreatedAt = createdAt
		product.UpdatedAt = updatedAt
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// UpdateProduct modifies an existing product's fields.
// All fields are overwritten — send the complete product data.
func (r *ProductRepository) UpdateProduct(ctx context.Context, id int64, stockCode, description string, price float64, quantity int, category string) (*pb.Product, error) {
	query := `
		UPDATE products
		SET stock_code = $1, description = $2, price = $3, quantity = $4,
		    category = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
		RETURNING id, stock_code, description, price, quantity, category, created_at, updated_at
	`

	product := &pb.Product{}
	var createdAt, updatedAt string

	err := r.db.QueryRowContext(ctx, query, stockCode, description, price, quantity, category, id).Scan(
		&product.Id,
		&product.StockCode,
		&product.Description,
		&product.Price,
		&product.Quantity,
		&product.Category,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return nil, err
	}

	product.CreatedAt = createdAt
	product.UpdatedAt = updatedAt
	return product, nil
}

// DeleteProduct removes a product from the catalog by its ID.
func (r *ProductRepository) DeleteProduct(ctx context.Context, id int64) error {
	query := `DELETE FROM products WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	// Check that a row was actually deleted
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("product with ID %d not found", id)
	}

	return nil
}

// UpsertProductByStockCode inserts a product or updates it if a product
// with the same stock_code already exists.
// This is used during dataset import to avoid duplicate products.
func (r *ProductRepository) UpsertProductByStockCode(ctx context.Context, stockCode, description string, price float64, quantity int) error {
	query := `
		INSERT INTO products (stock_code, description, price, quantity, category)
		VALUES ($1, $2, $3, $4, 'Imported')
		ON CONFLICT (stock_code) DO UPDATE
		SET description = EXCLUDED.description,
		    price = GREATEST(products.price, EXCLUDED.price),
		    quantity = products.quantity + EXCLUDED.quantity,
		    updated_at = CURRENT_TIMESTAMP
	`

	_, err := r.db.ExecContext(ctx, query, stockCode, description, price, quantity)
	return err
}

// InsertInvoice stores a raw invoice record from the Kaggle dataset.
// These records preserve the original transaction data for analysis.
func (r *ProductRepository) InsertInvoice(ctx context.Context, invoiceNumber, stockCode, description string, quantity int, invoiceDate string, price float64, customerID int, country string) error {
	query := `
		INSERT INTO invoices (invoice_number, stock_code, description, quantity, invoice_date, price, customer_id, country)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.ExecContext(ctx, query, invoiceNumber, stockCode, description, quantity, invoiceDate, price, customerID, country)
	return err
}

// CreateUniqueStockCodeIndex creates a unique index on stock_code if it
// doesn't already exist. This is needed for the UPSERT during import.
func (r *ProductRepository) CreateUniqueStockCodeIndex(ctx context.Context) error {
	query := `CREATE UNIQUE INDEX IF NOT EXISTS idx_products_stock_code_unique ON products(stock_code)`
	_, err := r.db.ExecContext(ctx, query)
	return err
}
