// Package main — this file implements the data access layer (repository)
// for the Order service. It handles all database operations for
// orders and order items using PostgreSQL transactions.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	pb "generic-store/backend/proto/order"
)

// OrderRepository provides methods to interact with the orders
// and order_items tables in the order_db PostgreSQL database.
type OrderRepository struct {
	db *sql.DB // Database connection pool
}

// NewOrderRepository creates an OrderRepository with the given database connection.
func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// CreateOrder inserts a new order with its items in a single database transaction.
// A transaction ensures that either all items are created, or none are
// (atomicity). If any step fails, the entire operation is rolled back.
//
// Note: In this learning project, we use mock prices (1.99 per item).
// In production, you'd fetch actual prices from the product service.
func (r *OrderRepository) CreateOrder(ctx context.Context, userID int64, items []*pb.OrderItemInput) (*pb.Order, error) {
	// Begin a database transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	// If anything goes wrong, roll back the transaction.
	// If we commit successfully, this defer is a no-op.
	defer tx.Rollback()

	// Calculate total price.
	// Using a mock price of 1.99 per unit since we don't have
	// a gRPC connection to the product service from here.
	// In production, prices should be fetched from the product catalog.
	var total float64
	for _, item := range items {
		mockPrice := 1.99 // Placeholder price per unit
		total += mockPrice * float64(item.Quantity)
	}

	// Insert the order header
	var orderID int64
	var createdAt, updatedAt string
	orderQuery := `
		INSERT INTO orders (user_id, status, total)
		VALUES ($1, 'pending', $2)
		RETURNING id, created_at, updated_at
	`
	err = tx.QueryRowContext(ctx, orderQuery, userID, total).Scan(&orderID, &createdAt, &updatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Insert each order item as a separate row linked to the order
	var orderItems []*pb.OrderItem
	for _, item := range items {
		mockPrice := 1.99
		mockStockCode := fmt.Sprintf("SKU-%d", item.ProductId)
		mockDescription := fmt.Sprintf("Product #%d", item.ProductId)

		itemQuery := `
			INSERT INTO order_items (order_id, product_id, stock_code, description, quantity, price)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`
		var itemID int64
		err = tx.QueryRowContext(ctx, itemQuery,
			orderID, item.ProductId, mockStockCode, mockDescription,
			item.Quantity, mockPrice,
		).Scan(&itemID)
		if err != nil {
			return nil, fmt.Errorf("failed to create order item: %w", err)
		}

		// Build the response OrderItem
		orderItems = append(orderItems, &pb.OrderItem{
			Id:          itemID,
			ProductId:   item.ProductId,
			StockCode:   mockStockCode,
			Description: mockDescription,
			Quantity:    item.Quantity,
			Price:       mockPrice,
		})
	}

	// Commit the transaction — this makes all changes permanent
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Build and return the complete order
	return &pb.Order{
		Id:        orderID,
		UserId:    userID,
		Status:    "pending",
		Total:     total,
		Items:     orderItems,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

// GetOrderByID retrieves an order and all its items by order ID.
func (r *OrderRepository) GetOrderByID(ctx context.Context, orderID int64) (*pb.Order, error) {
	// Fetch the order header
	orderQuery := `
		SELECT id, user_id, status, total, created_at, updated_at
		FROM orders
		WHERE id = $1
	`

	order := &pb.Order{}
	var createdAt, updatedAt string
	err := r.db.QueryRowContext(ctx, orderQuery, orderID).Scan(
		&order.Id, &order.UserId, &order.Status, &order.Total,
		&createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	order.CreatedAt = createdAt
	order.UpdatedAt = updatedAt

	// Fetch all items belonging to this order
	itemsQuery := `
		SELECT id, product_id, stock_code, description, quantity, price
		FROM order_items
		WHERE order_id = $1
		ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(ctx, itemsQuery, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		item := &pb.OrderItem{}
		if err := rows.Scan(
			&item.Id, &item.ProductId, &item.StockCode,
			&item.Description, &item.Quantity, &item.Price,
		); err != nil {
			return nil, err
		}
		order.Items = append(order.Items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return order, nil
}

// ListOrders fetches orders with optional user and status filtering.
// Parameters:
//   - userID: filter by user (0 = all users)
//   - limit/offset: pagination
//   - statusFilter: optional status filter (empty = all statuses)
func (r *OrderRepository) ListOrders(ctx context.Context, userID int64, limit, offset int, statusFilter string) ([]*pb.Order, int, error) {
	// Build dynamic WHERE clause
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if userID > 0 {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argIndex))
		args = append(args, userID)
		argIndex++
	}

	if statusFilter != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, statusFilter)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM orders %s", whereClause)
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Fetch paginated orders
	query := fmt.Sprintf(`
		SELECT id, user_id, status, total, created_at, updated_at
		FROM orders
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var orders []*pb.Order
	for rows.Next() {
		order := &pb.Order{}
		var createdAt, updatedAt string
		if err := rows.Scan(
			&order.Id, &order.UserId, &order.Status, &order.Total,
			&createdAt, &updatedAt,
		); err != nil {
			return nil, 0, err
		}
		order.CreatedAt = createdAt
		order.UpdatedAt = updatedAt
		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	// Fetch items for each order
	// Note: In production, this N+1 query pattern should be optimized
	// with a JOIN or batch query for better performance.
	for _, order := range orders {
		items, err := r.getOrderItems(ctx, order.Id)
		if err != nil {
			return nil, 0, err
		}
		order.Items = items
	}

	return orders, total, nil
}

// getOrderItems fetches all line items for a specific order.
// This is a helper used by ListOrders and GetOrderByID.
func (r *OrderRepository) getOrderItems(ctx context.Context, orderID int64) ([]*pb.OrderItem, error) {
	query := `
		SELECT id, product_id, stock_code, description, quantity, price
		FROM order_items
		WHERE order_id = $1
		ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*pb.OrderItem
	for rows.Next() {
		item := &pb.OrderItem{}
		if err := rows.Scan(
			&item.Id, &item.ProductId, &item.StockCode,
			&item.Description, &item.Quantity, &item.Price,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

// UpdateOrderStatus changes the status of an order and returns the updated order.
func (r *OrderRepository) UpdateOrderStatus(ctx context.Context, orderID int64, status string) (*pb.Order, error) {
	query := `
		UPDATE orders
		SET status = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	result, err := r.db.ExecContext(ctx, query, status, orderID)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, fmt.Errorf("order with ID %d not found", orderID)
	}

	// Return the updated order with all its items
	return r.GetOrderByID(ctx, orderID)
}
