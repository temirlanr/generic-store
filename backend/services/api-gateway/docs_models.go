// Package main — this file defines plain Go structs used exclusively
// as Swagger documentation models. They describe the JSON shapes that
// each API endpoint accepts (request bodies) and returns (responses).
//
// These structs are separate from the protobuf-generated types so that
// Swagger can inspect them directly without needing to understand protobuf.
package main

// ─────────────────────────────────────────────────────────────────────────────
// Generic / shared
// ─────────────────────────────────────────────────────────────────────────────

// ErrorResponse is the standard JSON error returned on any failed request.
type ErrorResponse struct {
	Error string `json:"error" example:"invalid request"`
}

// ─────────────────────────────────────────────────────────────────────────────
// Auth models
// ─────────────────────────────────────────────────────────────────────────────

// RegisterBody is the request body for POST /api/auth/register.
type RegisterBody struct {
	Email    string `json:"email"    example:"user@example.com"`
	Password string `json:"password" example:"password123"`
	Name     string `json:"name"     example:"John Doe"`
}

// LoginBody is the request body for POST /api/auth/login.
type LoginBody struct {
	Email    string `json:"email"    example:"admin@store.com"`
	Password string `json:"password" example:"admin123"`
}

// UserResponse is the user object returned inside auth responses.
type UserResponse struct {
	ID        int64  `json:"id"         example:"1"`
	Email     string `json:"email"      example:"admin@store.com"`
	Name      string `json:"name"       example:"Store Admin"`
	Role      string `json:"role"       example:"admin"`
	CreatedAt string `json:"created_at" example:"2026-01-01T00:00:00Z"`
}

// AuthResponse is returned by the register and login endpoints.
type AuthResponse struct {
	Token string       `json:"token" example:"eyJhbGciOiJIUzI1NiJ9..."`
	User  UserResponse `json:"user"`
}

// MeResponse is returned by GET /api/auth/me.
type MeResponse struct {
	User UserResponse `json:"user"`
}

// UserListResponse is returned by GET /api/admin/users.
type UserListResponse struct {
	Users []UserResponse `json:"users"`
	Total int32          `json:"total" example:"42"`
}

// ─────────────────────────────────────────────────────────────────────────────
// Product models
// ─────────────────────────────────────────────────────────────────────────────

// ProductResponse is the product object returned by the API.
type ProductResponse struct {
	ID          int64   `json:"id"          example:"1"`
	StockCode   string  `json:"stock_code"  example:"85123A"`
	Description string  `json:"description" example:"WHITE HANGING HEART T-LIGHT HOLDER"`
	Price       float64 `json:"price"       example:"2.55"`
	Quantity    int32   `json:"quantity"    example:"100"`
	Category    string  `json:"category"    example:"General"`
	CreatedAt   string  `json:"created_at"  example:"2026-01-01T00:00:00Z"`
	UpdatedAt   string  `json:"updated_at"  example:"2026-01-01T00:00:00Z"`
}

// ProductListResponse is returned by GET /api/products.
type ProductListResponse struct {
	Products []ProductResponse `json:"products"`
	Total    int32             `json:"total" example:"500"`
}

// ProductWrapResponse wraps a single product, returned by create/update/get.
type ProductWrapResponse struct {
	Product ProductResponse `json:"product"`
}

// CreateProductBody is the request body for POST /api/admin/products.
type CreateProductBody struct {
	StockCode   string  `json:"stock_code"  example:"85123A"`
	Description string  `json:"description" example:"WHITE HANGING HEART T-LIGHT HOLDER"`
	Price       float64 `json:"price"       example:"2.55"`
	Quantity    int32   `json:"quantity"    example:"100"`
	Category    string  `json:"category"    example:"General"`
}

// UpdateProductBody is the request body for PUT /api/admin/products/:id.
type UpdateProductBody struct {
	StockCode   string  `json:"stock_code"  example:"85123A"`
	Description string  `json:"description" example:"WHITE HANGING HEART T-LIGHT HOLDER"`
	Price       float64 `json:"price"       example:"2.95"`
	Quantity    int32   `json:"quantity"    example:"50"`
	Category    string  `json:"category"    example:"General"`
}

// DeleteProductResponse is returned by DELETE /api/admin/products/:id.
type DeleteProductResponse struct {
	Success bool `json:"success" example:"true"`
}

// ImportDatasetResponse is returned after a successful dataset import.
type ImportDatasetResponse struct {
	ProductsImported int32  `json:"products_imported" example:"500"`
	InvoicesImported int32  `json:"invoices_imported" example:"5000"`
	Message          string `json:"message"           example:"Import complete"`
}

// ─────────────────────────────────────────────────────────────────────────────
// Order models
// ─────────────────────────────────────────────────────────────────────────────

// OrderItemInputDoc is the swagger documentation type for a single order line item.
// (The runtime type CreateOrderRequest / OrderItemInput are in order_handler.go.)
type OrderItemInputDoc struct {
	ProductID int64 `json:"product_id" example:"1"`
	Quantity  int32 `json:"quantity"   example:"2"`
}

// CreateOrderBody is the swagger documentation request body for POST /api/orders.
type CreateOrderBody struct {
	Items []OrderItemInputDoc `json:"items"`
}

// OrderItemResponse represents a single line item in an order response.
type OrderItemResponse struct {
	ID          int64   `json:"id"          example:"1"`
	ProductID   int64   `json:"product_id"  example:"1"`
	StockCode   string  `json:"stock_code"  example:"85123A"`
	Description string  `json:"description" example:"WHITE HANGING HEART T-LIGHT HOLDER"`
	Quantity    int32   `json:"quantity"    example:"2"`
	Price       float64 `json:"price"       example:"2.55"`
}

// OrderResponse represents a complete order.
type OrderResponse struct {
	ID        int64               `json:"id"         example:"1"`
	UserID    int64               `json:"user_id"    example:"1"`
	Status    string              `json:"status"     example:"pending"`
	Total     float64             `json:"total"      example:"5.10"`
	Items     []OrderItemResponse `json:"items"`
	CreatedAt string              `json:"created_at" example:"2026-01-01T00:00:00Z"`
	UpdatedAt string              `json:"updated_at" example:"2026-01-01T00:00:00Z"`
}

// OrderWrapResponse wraps a single order.
type OrderWrapResponse struct {
	Order OrderResponse `json:"order"`
}

// OrderListResponse is returned by list-orders endpoints.
type OrderListResponse struct {
	Orders []OrderResponse `json:"orders"`
	Total  int32           `json:"total" example:"10"`
}

// UpdateOrderStatusBody is the request body for PUT /api/admin/orders/:id/status.
type UpdateOrderStatusBody struct {
	// Status must be one of: pending, confirmed, shipped, delivered, cancelled
	Status string `json:"status" example:"shipped" enums:"pending,confirmed,shipped,delivered,cancelled"`
}

// ─────────────────────────────────────────────────────────────────────────────
// Ranking models
// ─────────────────────────────────────────────────────────────────────────────

// GetRankingsBody is the request body for POST /api/rankings.
type GetRankingsBody struct {
	Query      string  `json:"query"       example:"lamp"`
	ProductIDs []int64 `json:"product_ids" example:"1,2,3"`
	Limit      int32   `json:"limit"       example:"10"`
}

// RankedProductResponse represents a product with its predicted relevance score.
type RankedProductResponse struct {
	ProductID int64   `json:"product_id" example:"1"`
	Score     float64 `json:"score"      example:"0.95"`
}

// RankingsResponse is returned by POST /api/rankings.
type RankingsResponse struct {
	Products []RankedProductResponse `json:"products"`
}

// TrainModelBody is the request body for POST /api/admin/ranking/train.
type TrainModelBody struct {
	ModelType   string `json:"model_type"   example:"lambdamart" enums:"lambdamart,neural,linear"`
	DatasetPath string `json:"dataset_path" example:"/data/training.csv"`
}

// TrainModelResp is returned by POST /api/admin/ranking/train.
type TrainModelResp struct {
	Success bool   `json:"success"  example:"true"`
	Message string `json:"message"  example:"Training started"`
	ModelID string `json:"model_id" example:"model-2026-01"`
}

// ModelStatusResp is returned by GET /api/admin/ranking/status.
type ModelStatusResp struct {
	ModelLoaded bool   `json:"model_loaded" example:"false"`
	ModelID     string `json:"model_id"     example:""`
	ModelType   string `json:"model_type"   example:""`
	TrainedAt   string `json:"trained_at"   example:""`
}
