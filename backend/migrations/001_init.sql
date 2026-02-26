-- ============================================================
-- Database Initialization Script for Generic Store
-- This script creates all required databases and tables.
-- Run this once when setting up the project:
--   psql -h localhost -U postgres -f migrations/001_init.sql
-- ============================================================

-- ============================================================
-- 1. AUTH DATABASE
-- Stores user accounts, credentials, and roles
-- ============================================================
CREATE DATABASE auth_db;

\c auth_db;

-- Users table: stores registered user accounts
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,                          -- Unique user identifier (auto-increment)
    email VARCHAR(255) UNIQUE NOT NULL,              -- User's email address (must be unique)
    password_hash VARCHAR(255) NOT NULL,             -- Bcrypt-hashed password
    name VARCHAR(255) NOT NULL,                      -- User's display name
    role VARCHAR(50) NOT NULL DEFAULT 'user',        -- Role: 'user' or 'admin'
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- Account creation timestamp
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP   -- Last update timestamp
);

-- Index on email for fast lookups during login
CREATE INDEX idx_users_email ON users(email);

-- Seed a default admin user
-- Password: admin123 (bcrypt hash, cost=10)
INSERT INTO users (email, password_hash, name, role) VALUES
    ('admin@store.com', '$2a$10$th5s/W0i45nsxQp/DV9XC.2lji.3qiRYqTYd7ienSqv.KeC0RF4uG', 'Store Admin', 'admin');

-- ============================================================
-- 2. PRODUCT DATABASE
-- Stores product catalog and imported invoice data
-- ============================================================
CREATE DATABASE product_db;

\c product_db;

-- Products table: the main product catalog
CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,                          -- Unique product identifier
    stock_code VARCHAR(50) NOT NULL,                 -- Product SKU/stock code from dataset
    description TEXT,                                -- Human-readable product description
    price DECIMAL(10,2) NOT NULL DEFAULT 0,          -- Unit price in GBP
    quantity INTEGER NOT NULL DEFAULT 0,              -- Available stock quantity
    category VARCHAR(100) DEFAULT 'General',         -- Product category for filtering
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- When product was added
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP   -- When product was last modified
);

-- Index on stock_code for dataset import deduplication
CREATE INDEX idx_products_stock_code ON products(stock_code);

-- Full-text search index on description for product search
CREATE INDEX idx_products_description ON products USING gin(to_tsvector('english', description));

-- Invoices table: raw imported data from the Kaggle dataset
-- This preserves the original invoice records for analysis
CREATE TABLE IF NOT EXISTS invoices (
    id SERIAL PRIMARY KEY,                          -- Unique record identifier
    invoice_number VARCHAR(50) NOT NULL,             -- Original invoice number
    stock_code VARCHAR(50) NOT NULL,                 -- Product stock code
    description TEXT,                                -- Product description from invoice
    quantity INTEGER NOT NULL,                        -- Quantity in this transaction
    invoice_date TIMESTAMP,                          -- Date and time of the invoice
    price DECIMAL(10,2),                             -- Unit price at time of sale
    customer_id INTEGER,                             -- Customer identifier from dataset
    country VARCHAR(100)                             -- Customer's country
);

-- Indexes for common queries on invoice data
CREATE INDEX idx_invoices_invoice_number ON invoices(invoice_number);
CREATE INDEX idx_invoices_customer_id ON invoices(customer_id);
CREATE INDEX idx_invoices_stock_code ON invoices(stock_code);

-- ============================================================
-- 3. ORDER DATABASE
-- Stores customer orders and order line items
-- ============================================================
CREATE DATABASE order_db;

\c order_db;

-- Orders table: each row represents a customer's purchase order
CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,                          -- Unique order identifier
    user_id INTEGER NOT NULL,                        -- Reference to the user who placed the order
    status VARCHAR(50) NOT NULL DEFAULT 'pending',   -- Order status: pending, confirmed, shipped, delivered, cancelled
    total DECIMAL(10,2) NOT NULL DEFAULT 0,          -- Total order amount
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- When the order was placed
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP   -- When the order was last updated
);

-- Index on user_id for fetching a user's orders
CREATE INDEX idx_orders_user_id ON orders(user_id);

-- Order items table: individual line items within an order
CREATE TABLE IF NOT EXISTS order_items (
    id SERIAL PRIMARY KEY,                          -- Unique item identifier
    order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE, -- Parent order
    product_id INTEGER NOT NULL,                     -- Reference to the product
    stock_code VARCHAR(50),                          -- Product stock code (denormalized for display)
    description TEXT,                                -- Product description (denormalized for display)
    quantity INTEGER NOT NULL,                        -- Quantity ordered
    price DECIMAL(10,2) NOT NULL                     -- Unit price at time of order
);

-- Index on order_id for fetching items in an order
CREATE INDEX idx_order_items_order_id ON order_items(order_id);
