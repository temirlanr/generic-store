# gRPC Cheat Sheet — How It Works in This Project

---

## 1. What is gRPC?

```
Traditional REST:          gRPC:
Client → JSON over HTTP    Client → Binary (protobuf) over HTTP/2
Slow serialization         Fast serialization
No contract enforced       .proto file = strict contract
```

**In this project:**
```
React Frontend
     │
     │ HTTP/REST (JSON)
     ▼
API Gateway (:8080)          ← only HTTP-facing service
     │
     │ gRPC (protobuf, HTTP/2)
     ├──→ Auth Service    (:50051)
     ├──→ Product Service (:50052)
     ├──→ Order Service   (:50053)
     └──→ Ranking Service (:50054)
```

---

## 2. The `.proto` File — The Contract

Everything starts here. The `.proto` file defines:
- **Messages** — the data structures (like structs)
- **Services** — the available RPC methods (like interfaces)

````protobuf
syntax = "proto3";                          // always proto3 in this project
package product;                            // namespace
option go_package = "generic-store/backend/proto/product"; // Go import path

// ── MESSAGES ─────────────────────────────────────────────────────────────
// A Message is like a Go struct — defines the shape of request/response data.

// Request message — what the caller SENDS
message GetProductRequest {
    int64 id = 1;   // field name = type, the "= 1" is the field NUMBER (not a value!)
                    // field numbers are used in binary encoding, never change them!
}

// Response message — what the server RETURNS
message Product {
    int64  id          = 1;
    string stock_code  = 2;
    string description = 3;
    double price       = 4;
}

// ── SERVICE ─────────────────────────────────────────────────────────────
// A Service is like a Go interface — defines the available RPC methods.

service ProductService {
    rpc GetProduct   (GetProductRequest)   returns (Product);
    rpc ListProducts (ListProductsRequest) returns (ListProductsResponse);
    rpc ImportDataset(ImportDatasetRequest) returns (ImportDatasetResponse);
}
````

---

## 3. Code Generation — Proto → Go

Running `make proto` generates two Go files from each `.proto`:

````bash
# This command:
protoc \
  --go_out=. \           # generates product.pb.go   (message structs)
  --go-grpc_out=. \      # generates product_grpc.pb.go (client + server interfaces)
  proto/product/product.proto
````

**What gets generated:**

````go
// product.pb.go — GENERATED, do not edit manually
// Contains Go structs for every message in the .proto

type GetProductRequest struct {
    Id    int64   `protobuf:"varint,1,opt,name=id"`  // field number 1
    // ... protobuf internal fields
}

type Product struct {
    Id          int64   `protobuf:"varint,1,opt,name=id"`
    StockCode   string  `protobuf:"bytes,2,opt,name=stock_code"`
    Description string  `protobuf:"bytes,3,opt,name=description"`
    Price       float64 `protobuf:"fixed64,4,opt,name=price"`
}
````

````go
// product_grpc.pb.go — GENERATED, do not edit manually
// Contains the SERVER interface you must implement
// and the CLIENT stub you use to make calls

// ProductServiceServer — implement this in service.go
type ProductServiceServer interface {
    GetProduct(context.Context, *GetProductRequest) (*Product, error)
    ListProducts(context.Context, *ListProductsRequest) (*ListProductsResponse, error)
    ImportDataset(context.Context, *ImportDatasetRequest) (*ImportDatasetResponse, error)
    mustEmbedUnimplementedProductServiceServer()
}

// ProductServiceClient — use this in the API gateway to call the service
type ProductServiceClient interface {
    GetProduct(ctx context.Context, in *GetProductRequest, opts ...grpc.CallOption) (*Product, error)
    ListProducts(ctx context.Context, in *ListProductsRequest, opts ...grpc.CallOption) (*ListProductsResponse, error)
}
````

---

## 4. Server Side — Implementing the Service

````go
// ProductService implements the generated ProductServiceServer interface.
// The gRPC framework calls these methods when a client sends a request.
type ProductService struct {
    // IMPORTANT: always embed this — it provides default "not implemented"
    // responses for any RPC you haven't implemented yet.
    // Without it your struct won't satisfy the interface.
    pb.UnimplementedProductServiceServer

    // Repository handles all database operations (injected as dependency)
    repo *ProductRepository
}

// GetProduct handles the GetProduct RPC call.
// ctx   — carries deadlines/cancellation (always pass to DB calls)
// req   — the deserialized GetProductRequest message from the caller
// returns the Product message or a gRPC status error
func (s *ProductService) GetProduct(
    ctx context.Context,
    req *pb.GetProductRequest,
) (*pb.Product, error) {

    // 1. Validate input — return gRPC status errors, not plain errors
    if req.Id == 0 {
        return nil, status.Errorf(
            codes.InvalidArgument,  // maps to HTTP 400
            "product id is required",
        )
    }

    // 2. Call the repository (database layer)
    product, err := s.repo.GetByID(ctx, req.Id)
    if err != nil {
        return nil, status.Errorf(
            codes.Internal,         // maps to HTTP 500
            "failed to get product: %v", err,
        )
    }

    // 3. Not found case
    if product == nil {
        return nil, status.Errorf(
            codes.NotFound,         // maps to HTTP 404
            "product %d not found", req.Id,
        )
    }

    // 4. Return the protobuf message (NOT a plain Go struct)
    return product, nil
}
````

---

## 5. Server Side — Registering and Starting the Server

````go
func main() {
    port := getEnv("PRODUCT_SERVICE_PORT", "50052")

    // 1. Connect to the database
    db, err := sql.Open("postgres", dsn)

    // 2. Create the repository (handles SQL queries)
    repo := NewProductRepository(db)

    // 3. Create your service implementation
    svc := &ProductService{repo: repo}

    // 4. Create the gRPC server
    //    MaxRecvMsgSize raises the limit from 4MB so large .xlsx uploads work
    grpcServer := grpc.NewServer(
        grpc.MaxRecvMsgSize(200 * 1024 * 1024), // 200 MB
    )

    // 5. Register your service with the gRPC server
    //    This tells the server: "when a ProductService RPC arrives, call svc"
    pb.RegisterProductServiceServer(grpcServer, svc)

    // 6. Listen on a TCP port
    lis, err := net.Listen("tcp", ":"+port)

    // 7. Start serving — blocks forever, handles incoming gRPC calls
    grpcServer.Serve(lis)
}
````

---

## 6. Client Side — Calling the Service from the API Gateway

````go
// Establish a connection to the product service.
// grpc.Dial creates a CLIENT CHANNEL — a managed connection pool
// that handles reconnects, load balancing, etc.
productConn, err := grpc.Dial(
    "localhost:50052",                                    // address
    grpc.WithTransportCredentials(insecure.NewCredentials()), // no TLS (dev only)
    grpc.WithDefaultCallOptions(
        grpc.MaxCallSendMsgSize(200*1024*1024),           // raise send limit for file upload
    ),
)
defer productConn.Close()  // always close when done

// Create the CLIENT STUB — a generated object that looks like a local function
// but actually sends gRPC calls over the network
productClient := pb.NewProductServiceClient(productConn)
// productClient is now passed into ProductHandler
````

````go
// ProductHandler holds the gRPC client stub and exposes HTTP endpoints.
type ProductHandler struct {
    // client is the generated stub — calling client.GetProduct(...)
    // serializes args to protobuf, sends over gRPC, deserializes response
    client pb.ProductServiceClient
}

// GetProduct handles GET /api/products/:id
// It translates the HTTP request into a gRPC call
func (h *ProductHandler) GetProduct(c *gin.Context) {

    // 1. Parse HTTP request
    id, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        c.JSON(400, gin.H{"error": "invalid id"})
        return
    }

    // 2. Call the gRPC service — looks like a local function call!
    //    Under the hood: serializes to protobuf → HTTP/2 → product service
    //    → executes GetProduct() → serializes response → returns here
    product, err := h.client.GetProduct(
        c.Request.Context(),           // pass context for timeout/cancellation
        &pb.GetProductRequest{Id: id}, // protobuf request message
    )

    // 3. Handle gRPC errors by mapping to HTTP status codes
    if err != nil {
        // status.Code() extracts the gRPC error code
        if status.Code(err) == codes.NotFound {
            c.JSON(404, gin.H{"error": "product not found"})
        } else {
            c.JSON(500, gin.H{"error": err.Error()})
        }
        return
    }

    // 4. Return JSON to the frontend
    c.JSON(200, product)
}
````

---

## 7. gRPC Error Codes → HTTP Status Mapping

```
gRPC Code              HTTP  When to use
─────────────────────────────────────────────────────────
codes.OK               200   Success
codes.InvalidArgument  400   Bad input (missing/wrong field)
codes.Unauthenticated  401   Missing or invalid JWT
codes.PermissionDenied 403   Valid JWT but wrong role
codes.NotFound         404   Resource doesn't exist
codes.AlreadyExists    409   Duplicate (e.g. email taken)
codes.Internal         500   Database error, unexpected failure
codes.Unavailable      503   Service is down
```

````go
// Server: return a gRPC error
return nil, status.Errorf(codes.NotFound, "product %d not found", id)

// Client (gateway): check the error code
if status.Code(err) == codes.NotFound {
    c.JSON(404, gin.H{"error": "not found"})
}
````

---

## 8. Data Flow — Full Request Lifecycle

```
Browser
  │  GET /api/products/42
  │  Authorization: Bearer eyJhbG...
  ▼
Gin Router (api-gateway :8080)
  │  corsMiddleware() → adds CORS headers
  │  authMiddleware.Authenticate() → validates JWT, sets userID in context
  ▼
ProductHandler.GetProduct(c *gin.Context)
  │  parses id=42 from URL
  │  calls h.client.GetProduct(ctx, &pb.GetProductRequest{Id: 42})
  │
  │  [serialized to protobuf binary over HTTP/2]
  │
  ▼
ProductService.GetProduct(ctx, req) on :50052
  │  validates req.Id != 0
  │  calls r.repo.GetByID(ctx, 42)
  ▼
PostgreSQL (product_db)
  │  SELECT * FROM products WHERE id = 42
  ▼
ProductRepository.GetByID returns *pb.Product
  ▼
ProductService returns *pb.Product to gRPC framework
  │  [serialized to protobuf binary over HTTP/2]
  ▼
ProductHandler receives *pb.Product
  │  c.JSON(200, product)  → serialized to JSON
  ▼
Browser receives:
  {"id":42,"stock_code":"ABC","description":"Widget","price":9.99}
```

---

## 9. Protobuf Field Types Quick Reference

```
Proto type    Go type       Notes
──────────────────────────────────────────────────
string        string
int32         int32
int64         int64
double        float64       use for prices
float         float32
bool          bool
bytes         []byte        use for file uploads
repeated T    []T           like a slice/array
message T     *T            nested struct (pointer)
```

````protobuf
// Example from this project — ImportDatasetRequest
message ImportDatasetRequest {
    string file_path = 1;   // legacy: local path on server
    bytes  file_data = 2;   // new: raw file bytes uploaded by client
}
// "repeated" example
message ListProductsResponse {
    repeated Product products = 1;  // []Product in Go
    int32            total    = 2;
}
````

---

## 10. Quick Reference Commands

````powershell
# Generate Go code from all .proto files
cd backend && make proto

# Run a single service locally
cd backend/services/product && go run .

# Run the whole stack
docker compose up --build

# Test a gRPC service directly (without the gateway) using grpcurl
grpcurl -plaintext localhost:50052 product.ProductService/ListProducts

# Check which gRPC services are registered on a port
grpcurl -plaintext localhost:50052 list
````

---
