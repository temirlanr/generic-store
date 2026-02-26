Here's a comprehensive Go syntax cheat sheet:

---

# Go Programming Language — Cheat Sheet

## 1. Package & Imports
```go
// Every file starts with a package declaration
package main                    // executable program
package service                 // library package

// Import single package
import "fmt"

// Import multiple packages (preferred style)
import (
    "fmt"                       // standard library
    "os"
    "net/http"

    "google.golang.org/grpc"    // third-party package
    pb "generic-store/backend/proto/product" // alias import
    _ "generic-store/backend/docs"           // blank import (side-effects only)
)
```

---

## 2. Variables & Constants
```go
// Explicit type declaration
var name string = "Alice"
var age  int    = 30

// Type inferred by compiler
var city = "London"

// Short declaration (inside functions only)
name := "Alice"
age  := 30

// Multiple assignment
x, y := 10, 20

// Constants — value must be known at compile time
const Pi    = 3.14159
const Limit = 100

// Grouped constants
const (
    StatusOK    = 200
    StatusError = 500
)

// iota — auto-incrementing constant (great for enums)
type Role int
const (
    RoleUser  Role = iota // 0
    RoleAdmin             // 1
    RoleMod               // 2
)
```

---

## 3. Basic Types
```go
// Booleans
var flag bool = true

// Integers
var i   int   = 42       // platform size (32 or 64 bit)
var i8  int8  = 127      // -128 to 127
var i32 int32 = 2147483647
var i64 int64 = 9223372036854775807
var u   uint  = 42       // unsigned (no negatives)

// Floating point
var f32 float32 = 3.14
var f64 float64 = 3.14159265358979  // default for decimal literals

// Strings — immutable, UTF-8
var s string = "hello"
raw := `multi
line
string`                  // raw string literal (backticks)

// Byte & Rune
var b byte = 'A'         // alias for uint8
var r rune = '🎉'        // alias for int32, represents a Unicode code point

// Type conversion — Go NEVER converts implicitly
var x int   = 42
var y float64 = float64(x)   // explicit cast required
var z int   = int(y)
```

---

## 4. Functions
```go
// Basic function
func greet(name string) string {
    return "Hello, " + name
}

// Multiple return values (very common in Go)
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("cannot divide by zero")
    }
    return a / b, nil  // nil means "no error"
}

// Named return values — variables are declared automatically
func minMax(nums []int) (min, max int) {
    min, max = nums[0], nums[0]
    for _, n := range nums {
        if n < min { min = n }
        if n > max { max = n }
    }
    return  // "naked return" — returns named values
}

// Variadic function — accepts any number of arguments
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
sum(1, 2, 3)           // normal call
sum(nums...)           // spread a slice

// Anonymous function (lambda)
double := func(x int) int {
    return x * 2
}
result := double(5)    // 10

// Immediately invoked function
result := func(x int) int { return x * 2 }(5)

// Function as parameter (higher-order function)
func apply(f func(int) int, val int) int {
    return f(val)
}
```

---

## 5. Error Handling
```go
// The Go way — errors are values, not exceptions
result, err := divide(10, 0)
if err != nil {
    log.Printf("error: %v", err)  // handle the error
    return
}
fmt.Println(result)   // only use result when err == nil

// Creating errors
err1 := fmt.Errorf("something went wrong: %w", originalErr) // wraps error
err2 := errors.New("simple error message")

// Checking wrapped errors
if errors.Is(err, os.ErrNotExist) { ... }  // exact match in chain
var pathErr *os.PathError
if errors.As(err, &pathErr) { ... }         // type match in chain

// gRPC status errors (used throughout this project)
import "google.golang.org/grpc/status"
import "google.golang.org/grpc/codes"

return status.Errorf(codes.NotFound, "product %d not found", id)
return status.Errorf(codes.InvalidArgument, "name is required")
return status.Errorf(codes.Internal, "db error: %v", err)
```

---

## 6. Control Flow
```go
// if / else if / else — no parentheses around condition
if x > 0 {
    fmt.Println("positive")
} else if x < 0 {
    fmt.Println("negative")
} else {
    fmt.Println("zero")
}

// if with init statement (very common in Go)
if err := doSomething(); err != nil {
    return err  // err is scoped to this if block
}

// for — the ONLY loop keyword in Go
for i := 0; i < 10; i++ { }    // classic C-style for
for i < 10 { }                  // while-style
for { }                         // infinite loop (use break to exit)

// for range — iterate over collections
nums := []int{1, 2, 3}
for i, v := range nums {        // i = index, v = value
    fmt.Println(i, v)
}
for _, v := range nums { }      // _ discards the index
for i := range nums { }         // only index

m := map[string]int{"a": 1}
for key, val := range m { }     // iterate map

for ch := range channel { }     // iterate channel

// switch — no fallthrough by default
switch day {
case "Mon", "Tue":
    fmt.Println("weekday")
case "Sat", "Sun":
    fmt.Println("weekend")
default:
    fmt.Println("unknown")
}

// switch with no expression (replaces if-else chains)
switch {
case x < 0:
    fmt.Println("negative")
case x == 0:
    fmt.Println("zero")
default:
    fmt.Println("positive")
}

// defer — runs when surrounding function returns (LIFO order)
func readFile(path string) error {
    f, err := os.Open(path)
    if err != nil { return err }
    defer f.Close()  // guaranteed to run even if function panics
    // ... read file
}
```

---

## 7. Structs
```go
// Define a struct (like a class without methods)
type Product struct {
    ID          int64   // exported (capital = public)
    StockCode   string
    Description string
    Price       float64
    quantity    int     // unexported (lowercase = package-private)
}

// Create a struct
p1 := Product{ID: 1, StockCode: "ABC", Price: 9.99}  // named fields
p2 := Product{1, "ABC", "Widget", 9.99, 10}           // positional (avoid)
p3 := Product{}                                         // zero value

// Access fields
fmt.Println(p1.Price)
p1.Price = 14.99

// Pointer to struct
p := &Product{ID: 1}   // p is *Product
p.Price = 9.99         // Go auto-dereferences: same as (*p).Price

// Struct methods
func (p Product) String() string {         // value receiver — gets a copy
    return fmt.Sprintf("Product(%d)", p.ID)
}
func (p *Product) SetPrice(price float64) { // pointer receiver — modifies original
    p.Price = price
}
p1.SetPrice(19.99)

// Embedding — Go's version of inheritance
type TimestampedProduct struct {
    Product            // embed Product (all fields/methods promoted)
    CreatedAt time.Time
}
tp := TimestampedProduct{}
tp.Price = 9.99        // access embedded field directly
```

---

## 8. Interfaces
```go
// Interface — defines behaviour, not data
type Repository interface {
    GetByID(id int64) (*Product, error)
    List(page, pageSize int) ([]*Product, error)
    Create(p *Product) (int64, error)
}

// Any type that implements all methods satisfies the interface
// No "implements" keyword needed — it's implicit
type PostgresRepo struct { db *sql.DB }

func (r *PostgresRepo) GetByID(id int64) (*Product, error) { ... }
func (r *PostgresRepo) List(page, pageSize int) ([]*Product, error) { ... }
func (r *PostgresRepo) Create(p *Product) (int64, error) { ... }

// PostgresRepo now satisfies Repository — use it anywhere Repository is expected
var repo Repository = &PostgresRepo{db: db}

// Empty interface — accepts ANY value (like Object in Java)
var anything interface{} = 42
anything = "hello"
anything = struct{ X int }{X: 1}

// In Go 1.18+ you can write: any (alias for interface{})
var v any = 3.14

// Type assertion — extract concrete type from interface
val, ok := anything.(string)  // ok = false if not a string (safe)
val     := anything.(string)  // panics if not a string (unsafe)

// Type switch
switch v := anything.(type) {
case int:    fmt.Println("int:", v)
case string: fmt.Println("string:", v)
default:     fmt.Println("unknown type")
}
```

---

## 9. Collections
```go
// ----- ARRAYS — fixed size, rarely used directly -----
var arr [3]int = [3]int{1, 2, 3}
arr[0] = 10

// ----- SLICES — dynamic arrays, used everywhere -----
s := []int{1, 2, 3}           // slice literal
s = append(s, 4, 5)           // add elements (may reallocate)
s2 := s[1:3]                  // slice of slice [2,3] (shares memory!)
length := len(s)               // number of elements
capacity := cap(s)             // allocated capacity

// Make a slice with length and capacity
s3 := make([]int, 5)          // [0,0,0,0,0]
s4 := make([]int, 0, 10)      // empty, capacity 10

// Iterate
for i, v := range s { ... }

// ----- MAPS — key/value store, like a dictionary -----
m := map[string]int{           // map literal
    "alice": 30,
    "bob":   25,
}
m["charlie"] = 28              // add/update
val := m["alice"]              // read (returns zero value if missing)
val, ok := m["dave"]           // ok = false if key doesn't exist
delete(m, "bob")               // remove key

// Make an empty map
m2 := make(map[string]int)

// Iterate
for key, val := range m { ... }
```

---

## 10. Pointers
```go
x := 42
p := &x           // p is *int — holds the memory address of x
fmt.Println(*p)   // dereference: prints 42
*p = 100          // change x through pointer
fmt.Println(x)    // prints 100

// Why use pointers?
// 1. Modify a value in a function (pass by reference)
// 2. Avoid copying large structs
// 3. Allow nil (optional/nullable values)

func increment(n *int) { *n++ }
increment(&x)     // pass address of x

// nil pointer
var ptr *int      // zero value of pointer is nil
if ptr != nil { fmt.Println(*ptr) }  // always check before dereferencing
```

---

## 11. Goroutines & Channels
```go
// Goroutine — lightweight thread, started with "go" keyword
go func() {
    fmt.Println("running concurrently")
}()

go someFunction()   // run any function concurrently

// Channel — typed pipe for communication between goroutines
ch := make(chan int)        // unbuffered channel (blocks until received)
ch := make(chan int, 10)    // buffered channel (blocks only when full)

ch <- 42                    // send value (blocks if no receiver)
val := <-ch                 // receive value (blocks if nothing sent)
close(ch)                   // close channel (signals no more sends)

// WaitGroup — wait for goroutines to finish
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    wg.Add(1)              // increment counter before goroutine
    go func(n int) {
        defer wg.Done()    // decrement counter when done
        fmt.Println(n)
    }(i)
}
wg.Wait()                  // block until counter reaches 0

// Mutex — protect shared data from concurrent access
var mu sync.Mutex
mu.Lock()
sharedData++               // only one goroutine at a time
mu.Unlock()

// select — receive from multiple channels (like switch for channels)
select {
case msg := <-ch1:
    fmt.Println("from ch1:", msg)
case msg := <-ch2:
    fmt.Println("from ch2:", msg)
case <-time.After(5 * time.Second):
    fmt.Println("timeout")
}
```

---

## 12. Context
```go
// Context carries deadlines, cancellation signals, and request-scoped values
// Every gRPC handler receives a ctx context.Context as first argument

import "context"

// Create contexts
ctx := context.Background()                        // root context, never cancelled
ctx := context.TODO()                              // placeholder when unsure
ctx, cancel := context.WithTimeout(ctx, 5*time.Second) // auto-cancel after 5s
ctx, cancel := context.WithDeadline(ctx, time.Now().Add(time.Minute))
ctx, cancel := context.WithCancel(ctx)             // manual cancel

defer cancel()   // ALWAYS call cancel to free resources

// Pass values through context (use typed keys to avoid collisions)
type ctxKey string
ctx = context.WithValue(ctx, ctxKey("userID"), 42)
val := ctx.Value(ctxKey("userID")).(int)           // retrieve value

// Check if context is done
select {
case <-ctx.Done():
    fmt.Println("cancelled:", ctx.Err())
default:
    // still running
}
```

---

## 13. Common Patterns in This Project
```go
// ---- getEnv helper (used in every service main.go) ----
func getEnv(key, defaultValue string) string {
    if val := os.Getenv(key); val != "" {
        return val
    }
    return defaultValue
}

// ---- gRPC service implementation pattern ----
type ProductService struct {
    pb.UnimplementedProductServiceServer  // embed to satisfy interface
    repo *ProductRepository               // dependency injected
}

func (s *ProductService) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.Product, error) {
    // validate input
    if req.Id == 0 {
        return nil, status.Errorf(codes.InvalidArgument, "id required")
    }
    // call repository
    product, err := s.repo.GetByID(req.Id)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "db error: %v", err)
    }
    return product, nil
}

// ---- database/sql pattern ----
// Query multiple rows
rows, err := r.db.QueryContext(ctx, "SELECT id, name FROM products WHERE price > $1", minPrice)
if err != nil { return nil, err }
defer rows.Close()   // always close rows

var products []*Product
for rows.Next() {
    p := &Product{}
    if err := rows.Scan(&p.ID, &p.Name); err != nil { return nil, err }
    products = append(products, p)
}
return products, rows.Err()  // check for iteration errors

// Query single row
row := r.db.QueryRowContext(ctx, "SELECT id, name FROM products WHERE id = $1", id)
p := &Product{}
if err := row.Scan(&p.ID, &p.Name); err == sql.ErrNoRows {
    return nil, nil  // not found
} else if err != nil {
    return nil, err
}

// Insert and get generated ID
var newID int64
err := r.db.QueryRowContext(ctx,
    "INSERT INTO products (name, price) VALUES ($1, $2) RETURNING id",
    p.Name, p.Price,
).Scan(&newID)
```

---

## 14. String Formatting (`fmt`)
```go
fmt.Println("hello", 42)          // print with newline
fmt.Printf("name: %s, age: %d\n", name, age)  // formatted print
s := fmt.Sprintf("id=%d", 42)     // format to string (use this most)
err := fmt.Errorf("failed: %w", originalErr)   // format to error

// Format verbs
%v   // default format (works for anything)
%+v  // struct with field names: {ID:1 Name:Alice}
%#v  // Go syntax representation
%T   // type of value: main.Product
%d   // integer (decimal)
%f   // float: 3.141593
%.2f // float with 2 decimal places: 3.14
%s   // string
%q   // quoted string: "hello"
%t   // boolean: true/false
%p   // pointer address: 0xc000012345
%w   // wrap error (only in fmt.Errorf)
```

---

## 15. Useful Standard Library Packages
```go
"fmt"           // printing, formatting, errors
"os"            // file system, env vars, process
"log"           // logging (use in services)
"net/http"      // HTTP server/client
"encoding/json" // JSON marshal/unmarshal
"database/sql"  // database access
"time"          // dates, durations, timers
"context"       // request cancellation/timeout
"strings"       // string manipulation
"strconv"       // string ↔ number conversion
"errors"        // error creation and inspection
"sync"          // Mutex, WaitGroup, Once
"io"            // Reader/Writer interfaces
"bytes"         // byte buffer
"math/rand"     // random numbers
"sort"          // sorting slices
"path/filepath" // file path manipulation
```

---

Save this file as `GO_CHEATSHEET.md` in the project root and open it anytime with `Ctrl+Shift+V` in VS Code for rendered Markdown.