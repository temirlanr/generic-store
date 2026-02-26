// Package main — this file implements the gRPC OrderService interface.
// It contains business logic for creating orders, fetching order details,
// listing orders, and updating order statuses.
package main

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "generic-store/backend/proto/order"
)

// OrderServiceServer implements the gRPC OrderService interface.
// It orchestrates order operations between the handler and repository layers.
type OrderServiceServer struct {
	// Embedded for forward compatibility with new proto methods
	pb.UnimplementedOrderServiceServer

	// repo handles all database operations for orders
	repo *OrderRepository
}

// NewOrderServiceServer constructs an OrderServiceServer with the given repository.
func NewOrderServiceServer(repo *OrderRepository) *OrderServiceServer {
	return &OrderServiceServer{repo: repo}
}

// CreateOrder places a new order for a user.
// Steps:
//  1. Validate the request has items
//  2. Calculate the total price from item quantities and prices
//  3. Create the order and order items in a database transaction
//  4. Return the complete order with calculated totals
//
// Note: In a production system, you would also verify product availability
// and reserve stock. For this learning project, we trust the input prices.
func (s *OrderServiceServer) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	// Validate the request
	if req.UserId <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "valid user_id is required")
	}
	if len(req.Items) == 0 {
		return nil, status.Errorf(codes.InvalidArgument, "order must contain at least one item")
	}

	// Create the order in the database (handles transaction logic)
	order, err := s.repo.CreateOrder(ctx, req.UserId, req.Items)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create order: %v", err)
	}

	return &pb.CreateOrderResponse{Order: order}, nil
}

// GetOrder retrieves a specific order by its ID.
// The user_id parameter is used for authorization:
//   - Regular users can only view their own orders
//   - Admin users (user_id = 0 in request) can view any order
func (s *OrderServiceServer) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.GetOrderResponse, error) {
	if req.Id <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "valid order ID is required")
	}

	order, err := s.repo.GetOrderByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "order not found: %v", err)
	}

	// Authorization check: if user_id is specified (non-zero),
	// verify the order belongs to that user
	if req.UserId > 0 && order.UserId != req.UserId {
		return nil, status.Errorf(codes.PermissionDenied, "you do not have access to this order")
	}

	return &pb.GetOrderResponse{Order: order}, nil
}

// ListOrders returns a paginated list of orders.
// Filtering behavior:
//   - If user_id > 0: returns only that user's orders
//   - If user_id = 0: returns all orders (admin use case)
//   - Optional status filter narrows results further
func (s *OrderServiceServer) ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	// Apply default pagination
	page := req.Page
	limit := req.Limit
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}

	offset := (page - 1) * limit

	// Fetch orders from database with optional user and status filtering
	orders, total, err := s.repo.ListOrders(ctx, req.UserId, int(limit), int(offset), req.Status)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list orders: %v", err)
	}

	return &pb.ListOrdersResponse{
		Orders: orders,
		Total:  int32(total),
	}, nil
}

// UpdateOrderStatus changes the status of an order.
// Valid statuses: "pending", "confirmed", "shipped", "delivered", "cancelled".
// Only admins should be able to call this (enforced at the gateway level).
func (s *OrderServiceServer) UpdateOrderStatus(ctx context.Context, req *pb.UpdateOrderStatusRequest) (*pb.UpdateOrderStatusResponse, error) {
	if req.Id <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "valid order ID is required")
	}

	// Validate the status value
	validStatuses := map[string]bool{
		"pending":   true,
		"confirmed": true,
		"shipped":   true,
		"delivered": true,
		"cancelled": true,
	}
	if !validStatuses[req.Status] {
		return nil, status.Errorf(codes.InvalidArgument, "invalid status: must be one of pending, confirmed, shipped, delivered, cancelled")
	}

	order, err := s.repo.UpdateOrderStatus(ctx, req.Id, req.Status)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update order status: %v", err)
	}

	return &pb.UpdateOrderStatusResponse{Order: order}, nil
}
