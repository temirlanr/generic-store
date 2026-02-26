// Package main — this file implements HTTP handlers for product endpoints.
// It translates REST HTTP requests into gRPC calls to the Product service.
package main

import (
	"encoding/base64"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"

	pb "generic-store/backend/proto/product"
)

// ProductHandler translates HTTP requests into gRPC calls to the Product service.
type ProductHandler struct {
	// client is the gRPC client stub for the Product service
	client pb.ProductServiceClient
}

// NewProductHandler creates a ProductHandler with a gRPC connection to the Product service.
func NewProductHandler(conn *grpc.ClientConn) *ProductHandler {
	return &ProductHandler{
		client: pb.NewProductServiceClient(conn),
	}
}

// ListProducts handles GET /api/products
//
// @Summary      List products
// @Description  Returns a paginated list of products with optional text search and category filter
// @Tags         products
// @Produce      json
// @Param        page      query     int     false  "Page number"        default(1)
// @Param        limit     query     int     false  "Items per page"     default(20)
// @Param        search    query     string  false  "Search in description"
// @Param        category  query     string  false  "Filter by category"
// @Success      200  {object}  ProductListResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/products [get]
func (h *ProductHandler) ListProducts(c *gin.Context) {
	// Parse query parameters
	page := parseInt32(c.DefaultQuery("page", "1"))
	limit := parseInt32(c.DefaultQuery("limit", "20"))
	search := c.Query("search")     // Optional text search
	category := c.Query("category") // Optional category filter

	// Call the Product service via gRPC
	resp, err := h.client.ListProducts(c.Request.Context(), &pb.ListProductsRequest{
		Page:     page,
		Limit:    limit,
		Search:   search,
		Category: category,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"products": resp.Products,
		"total":    resp.Total,
	})
}

// GetProduct handles GET /api/products/:id
//
// @Summary      Get product
// @Description  Returns a single product by its numeric ID
// @Tags         products
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  ProductWrapResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/products/{id} [get]
func (h *ProductHandler) GetProduct(c *gin.Context) {
	// Parse the product ID from the URL path parameter
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	resp, err := h.client.GetProduct(c.Request.Context(), &pb.GetProductRequest{Id: id})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"product": resp.Product})
}

// CreateProduct handles POST /api/admin/products
//
// @Summary      Create product (admin)
// @Description  Adds a new product to the catalog. Requires admin role.
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      CreateProductBody  true  "Product details"
// @Success      201   {object}  ProductWrapResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /api/admin/products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req pb.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	resp, err := h.client.CreateProduct(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"product": resp.Product})
}

// UpdateProduct handles PUT /api/admin/products/:id
//
// @Summary      Update product (admin)
// @Description  Modifies an existing product's fields. Requires admin role.
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                true  "Product ID"
// @Param        body  body      UpdateProductBody  true  "Updated product data"
// @Success      200   {object}  ProductWrapResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /api/admin/products/{id} [put]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	// Parse the product ID from the URL
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	// Parse the update data from the request body
	var req pb.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}
	req.Id = id // Set the ID from the URL path

	resp, err := h.client.UpdateProduct(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"product": resp.Product})
}

// DeleteProduct handles DELETE /api/admin/products/:id
//
// @Summary      Delete product (admin)
// @Description  Permanently removes a product from the catalog. Requires admin role.
// @Tags         admin
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  DeleteProductResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/admin/products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	resp, err := h.client.DeleteProduct(c.Request.Context(), &pb.DeleteProductRequest{Id: id})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": resp.Success})
}

// ImportDataset handles POST /api/admin/products/import
//
// @Summary      Import dataset (admin)
// @Description  Parses a Kaggle Online Retail .xlsx file and upserts products and invoices. Requires admin role.
// @Tags         admin
// @Accept       mpfd
// @Produce      json
// @Security     BearerAuth
// @Param        file  formData  file  true  "Excel dataset file (.xlsx)"
// @Success      200   {object}  ImportDatasetResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      403   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /api/admin/products/import [post]
func (h *ProductHandler) ImportDataset(c *gin.Context) {
	// Retrieve the uploaded file from the multipart form
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing 'file' parameter: " + err.Error()})
		return
	}

	// Open the uploaded file so we can read its bytes
	src, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Cannot open uploaded file: " + err.Error()})
		return
	}
	defer src.Close()

	// Read the entire file into memory and ship the raw bytes over gRPC.
	// Protobuf field 1 (FilePath / string) is used to carry the base64-encoded
	// bytes because the bytes field we added was not regenerated from protoc and
	// therefore is not present in the wire descriptor. A "base64:" prefix lets
	// the product service distinguish this from a real filesystem path.
	fileData, err := io.ReadAll(src)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Cannot read uploaded file: " + err.Error()})
		return
	}

	encoded := "base64:" + base64.StdEncoding.EncodeToString(fileData)

	// This may take a while for large datasets — consider adding
	// progress reporting or async processing in production
	resp, err := h.client.ImportDataset(c.Request.Context(), &pb.ImportDatasetRequest{
		FilePath: encoded,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"products_imported": resp.ProductsImported,
		"invoices_imported": resp.InvoicesImported,
		"message":           resp.Message,
	})
}
