// Package main — this file implements the gRPC ProductService interface.
// It contains business logic for product CRUD operations and dataset import.
package main

import (
	"context"
	"encoding/base64"
	"log"
	"os"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "generic-store/backend/proto/product"
)

// ProductServiceServer implements the gRPC ProductService interface.
// It provides CRUD operations for the product catalog and
// an import function for the Kaggle retail dataset.
type ProductServiceServer struct {
	// Embedded for forward compatibility with new proto methods
	pb.UnimplementedProductServiceServer

	// repo handles all database operations for products
	repo *ProductRepository
}

// NewProductServiceServer constructs a ProductServiceServer with the given repository.
func NewProductServiceServer(repo *ProductRepository) *ProductServiceServer {
	return &ProductServiceServer{repo: repo}
}

// CreateProduct adds a new product to the catalog.
// This endpoint is intended for admin users only
// (access control is enforced at the API Gateway).
func (s *ProductServiceServer) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductResponse, error) {
	// Validate required fields
	if req.StockCode == "" || req.Description == "" {
		return nil, status.Errorf(codes.InvalidArgument, "stock_code and description are required")
	}

	// Default price to 0 if negative (sanity check)
	if req.Price < 0 {
		return nil, status.Errorf(codes.InvalidArgument, "price cannot be negative")
	}

	// Persist the product in the database
	product, err := s.repo.CreateProduct(ctx, req.StockCode, req.Description, req.Price, int(req.Quantity), req.Category)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create product: %v", err)
	}

	return &pb.CreateProductResponse{Product: product}, nil
}

// GetProduct retrieves a single product by its unique ID.
// Available to all authenticated users.
func (s *ProductServiceServer) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductResponse, error) {
	product, err := s.repo.GetProductByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "product not found: %v", err)
	}

	return &pb.GetProductResponse{Product: product}, nil
}

// ListProducts returns a paginated list of products with optional
// search (text match on description) and category filtering.
// Available to all authenticated users.
func (s *ProductServiceServer) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	// Apply default pagination if values are missing or invalid
	page := req.Page
	limit := req.Limit
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}

	// Calculate SQL OFFSET from page number
	offset := (page - 1) * limit

	// Fetch products from database with filters
	products, total, err := s.repo.ListProducts(ctx, int(limit), int(offset), req.Search, req.Category)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list products: %v", err)
	}

	return &pb.ListProductsResponse{
		Products: products,
		Total:    int32(total),
	}, nil
}

// UpdateProduct modifies an existing product's details.
// Admin only — access control enforced at the API Gateway.
func (s *ProductServiceServer) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.UpdateProductResponse, error) {
	if req.Id <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "valid product ID is required")
	}

	product, err := s.repo.UpdateProduct(ctx, req.Id, req.StockCode, req.Description, req.Price, int(req.Quantity), req.Category)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update product: %v", err)
	}

	return &pb.UpdateProductResponse{Product: product}, nil
}

// DeleteProduct removes a product from the catalog by ID.
// Admin only — access control enforced at the API Gateway.
func (s *ProductServiceServer) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error) {
	if req.Id <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "valid product ID is required")
	}

	err := s.repo.DeleteProduct(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete product: %v", err)
	}

	return &pb.DeleteProductResponse{Success: true}, nil
}

// ImportDataset reads a Kaggle .xlsx file and populates the products
// and invoices tables. It processes both sheets ("Year 2009-2010" and
// "Year 2010-2011") and deduplicates products by stock_code.
// Admin only — access control enforced at the API Gateway.
//
// The caller may either:
//   - Supply raw .xlsx bytes in req.FileData (preferred — works across hosts/containers)
//   - Supply a host-local path in req.FilePath (legacy — only works if product service
//     and the file share the same filesystem)
func (s *ProductServiceServer) ImportDataset(ctx context.Context, req *pb.ImportDatasetRequest) (*pb.ImportDatasetResponse, error) {
	// Determine the path to the file the importer will read.
	// If the caller sent base64-encoded bytes ("base64:" prefix), decode them
	// and write to a temp file. This sidesteps the missing proto field for
	// binary data — the bytes are carried as a base64 string over field 1.
	filePath := req.FilePath

	if strings.HasPrefix(filePath, "base64:") {
		// Decode the base64-encoded .xlsx bytes
		rawBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(filePath, "base64:"))
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid base64 file data: %v", err)
		}

		// Write to a temporary file so the importer can use a file path
		tmpFile, err := os.CreateTemp("", "import-*.xlsx")
		if err != nil {
			return nil, status.Errorf(codes.Internal, "cannot create temp file: %v", err)
		}
		defer os.Remove(tmpFile.Name())

		if _, err = tmpFile.Write(rawBytes); err != nil {
			tmpFile.Close()
			return nil, status.Errorf(codes.Internal, "cannot write temp file: %v", err)
		}
		tmpFile.Close()

		filePath = tmpFile.Name()
	} else if len(req.FileData) > 0 {
		// FileData bytes path (future: when proto is properly regenerated)
		tmpFile, err := os.CreateTemp("", "import-*.xlsx")
		if err != nil {
			return nil, status.Errorf(codes.Internal, "cannot create temp file: %v", err)
		}
		defer os.Remove(tmpFile.Name())

		if _, err = tmpFile.Write(req.FileData); err != nil {
			tmpFile.Close()
			return nil, status.Errorf(codes.Internal, "cannot write temp file: %v", err)
		}
		tmpFile.Close()

		filePath = tmpFile.Name()
	}

	if filePath == "" {
		return nil, status.Errorf(codes.InvalidArgument, "either file_data or file_path is required")
	}

	// Use the dataset importer to parse the Excel file and insert data
	importer := NewDatasetImporter(s.repo)
	productsCount, invoicesCount, err := importer.Import(ctx, filePath)
	if err != nil {
		log.Printf("Dataset import error: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to import dataset: %v", err)
	}

	return &pb.ImportDatasetResponse{
		ProductsImported: int32(productsCount),
		InvoicesImported: int32(invoicesCount),
		Message:          "Dataset imported successfully",
	}, nil
}
