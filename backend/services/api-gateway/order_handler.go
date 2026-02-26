// Package main — this file implements HTTP handlers for order endpoints.
// It translates REST HTTP requests into gRPC calls to the Order service.
package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"

	pb "generic-store/backend/proto/order"
)

// OrderHandler translates HTTP requests into gRPC calls to the Order service.
type OrderHandler struct {
	// client is the gRPC client stub for the Order service
	client pb.OrderServiceClient
}

// NewOrderHandler creates an OrderHandler with a gRPC connection to the Order service.
func NewOrderHandler(conn *grpc.ClientConn) *OrderHandler {
	return &OrderHandler{
		client: pb.NewOrderServiceClient(conn),
	}
}

// CreateOrderRequest is the JSON structure for the create order HTTP request.
// We define a separate struct because the gRPC request uses protobuf types
// that don't map directly to idiomatic JSON.
type CreateOrderRequest struct {
	Items []OrderItemInput `json:"items"` // List of items to order
}

// OrderItemInput represents a single item in a create order request.
type OrderItemInput struct {
	ProductID int64 `json:"product_id"` // Product to order
	Quantity  int32 `json:"quantity"`   // How many to order
}

// CreateOrder handles POST /api/orders
//
// @Summary      Place an order
// @Description  Creates a new order for the authenticated user with the given items
// @Tags         orders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      CreateOrderBody  true  "Order items"
// @Success      201   {object}  OrderWrapResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /api/orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	// Get the authenticated user's ID from the JWT context
	userID, _ := c.Get("user_id")

	// Parse the order items from the request body
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	// Convert HTTP request items to gRPC protobuf items
	var grpcItems []*pb.OrderItemInput
	for _, item := range req.Items {
		grpcItems = append(grpcItems, &pb.OrderItemInput{
			ProductId: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	// Call the Order service via gRPC
	resp, err := h.client.CreateOrder(c.Request.Context(), &pb.CreateOrderRequest{
		UserId: userID.(int64),
		Items:  grpcItems,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"order": resp.Order})
}

// GetOrder handles GET /api/orders/:id
//
// @Summary      Get order
// @Description  Returns a specific order. Users can only access their own orders; admins can access any.
// @Tags         orders
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Order ID"
// @Success      200  {object}  OrderWrapResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/orders/{id} [get]
func (h *OrderHandler) GetOrder(c *gin.Context) {
	// Get the authenticated user's ID
	userID, _ := c.Get("user_id")
	role, _ := c.Get("role")

	// Parse the order ID from the URL
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	// If the user is admin, don't restrict by user_id (pass 0)
	// Otherwise, pass the user's ID for authorization check
	requestUserID := userID.(int64)
	if role.(string) == "admin" {
		requestUserID = 0
	}

	resp, err := h.client.GetOrder(c.Request.Context(), &pb.GetOrderRequest{
		Id:     id,
		UserId: requestUserID,
	})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"order": resp.Order})
}

// ListOrders handles GET /api/orders
//
// @Summary      List my orders
// @Description  Returns a paginated list of the authenticated user's orders
// @Tags         orders
// @Produce      json
// @Security     BearerAuth
// @Param        page    query     int     false  "Page number"    default(1)
// @Param        limit   query     int     false  "Items per page" default(20)
// @Param        status  query     string  false  "Filter by status (pending, confirmed, shipped, delivered, cancelled)"
// @Success      200     {object}  OrderListResponse
// @Failure      401     {object}  ErrorResponse
// @Failure      500     {object}  ErrorResponse
// @Router       /api/orders [get]
func (h *OrderHandler) ListOrders(c *gin.Context) {
	// Get the authenticated user's ID — only show their orders
	userID, _ := c.Get("user_id")

	page := parseInt32(c.DefaultQuery("page", "1"))
	limit := parseInt32(c.DefaultQuery("limit", "20"))
	status := c.Query("status") // Optional status filter

	resp, err := h.client.ListOrders(c.Request.Context(), &pb.ListOrdersRequest{
		UserId: userID.(int64), // Filter to this user's orders
		Page:   page,
		Limit:  limit,
		Status: status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orders": resp.Orders,
		"total":  resp.Total,
	})
}

// ListAllOrders handles GET /api/admin/orders
//
// @Summary      List all orders (admin)
// @Description  Returns a paginated list of all orders across all users. Requires admin role.
// @Tags         admin
// @Produce      json
// @Security     BearerAuth
// @Param        page    query     int     false  "Page number"    default(1)
// @Param        limit   query     int     false  "Items per page" default(20)
// @Param        status  query     string  false  "Filter by status"
// @Success      200     {object}  OrderListResponse
// @Failure      401     {object}  ErrorResponse
// @Failure      403     {object}  ErrorResponse
// @Failure      500     {object}  ErrorResponse
// @Router       /api/admin/orders [get]
func (h *OrderHandler) ListAllOrders(c *gin.Context) {
	page := parseInt32(c.DefaultQuery("page", "1"))
	limit := parseInt32(c.DefaultQuery("limit", "20"))
	status := c.Query("status")

	resp, err := h.client.ListOrders(c.Request.Context(), &pb.ListOrdersRequest{
		UserId: 0, // 0 means all users (admin view)
		Page:   page,
		Limit:  limit,
		Status: status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orders": resp.Orders,
		"total":  resp.Total,
	})
}

// UpdateOrderStatus handles PUT /api/admin/orders/:id/status
//
// @Summary      Update order status (admin)
// @Description  Changes an order's status. Requires admin role.
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                    true  "Order ID"
// @Param        body  body      UpdateOrderStatusBody  true  "New status"
// @Success      200   {object}  OrderWrapResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /api/admin/orders/{id}/status [put]
func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	// Parse the new status from the request body
	var body struct {
		Status string `json:"status"` // New status value
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	resp, err := h.client.UpdateOrderStatus(c.Request.Context(), &pb.UpdateOrderStatusRequest{
		Id:     id,
		Status: body.Status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"order": resp.Order})
}
