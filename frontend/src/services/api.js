// src/services/api.js — HTTP API client
// This module provides functions to call the backend REST API.
// It uses axios for HTTP requests and automatically includes
// the JWT token in the Authorization header when available.

import axios from 'axios';

// Base URL for the API Gateway.
// In development, the React dev server proxies /api requests to localhost:8080
// (configured in package.json "proxy" field).
// In production, set this to the actual API URL.
const API_BASE_URL = process.env.REACT_APP_API_URL || '/api';

// Create an axios instance with default configuration.
// All requests through this instance will use the base URL
// and include the auth token if available.
const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor: automatically attach the JWT token
// to every outgoing request if the user is logged in.
// The token is stored in localStorage after login/register.
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Response interceptor: handle common error cases globally.
// If we get a 401 (Unauthorized), the token may have expired,
// so we clear it and redirect to login.
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response && error.response.status === 401) {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      // Optionally redirect to login (commented out to avoid side effects):
      // window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

// ============================================================
// Auth API endpoints
// ============================================================

// Register a new user account.
// Returns: { user, token }
export const register = (email, password, name) =>
  api.post('/auth/register', { email, password, name });

// Login with email and password.
// Returns: { user, token }
export const login = (email, password) =>
  api.post('/auth/login', { email, password });

// Get the currently authenticated user's profile.
// Returns: { user }
export const getCurrentUser = () =>
  api.get('/auth/me');

// ============================================================
// Product API endpoints
// ============================================================

// Get a paginated list of products with optional search and category.
// Returns: { products, total }
export const getProducts = (page = 1, limit = 20, search = '', category = '') =>
  api.get('/products', { params: { page, limit, search, category } });

// Get a single product by its ID.
// Returns: { product }
export const getProduct = (id) =>
  api.get(`/products/${id}`);

// ============================================================
// Order API endpoints
// ============================================================

// Place a new order with the given items.
// items: [{ product_id, quantity }]
// Returns: { order }
export const createOrder = (items) =>
  api.post('/orders', { items });

// Get the current user's orders.
// Returns: { orders, total }
export const getOrders = (page = 1, limit = 20) =>
  api.get('/orders', { params: { page, limit } });

// Get a specific order by ID.
// Returns: { order }
export const getOrder = (id) =>
  api.get(`/orders/${id}`);

// ============================================================
// Ranking API endpoints
// ============================================================

// Get ranked products for a search query.
// Returns: { products: [{ product_id, score }] }
export const getRankings = (query, productIds, limit = 10) =>
  api.post('/rankings', { query, product_ids: productIds, limit });

// ============================================================
// Admin API endpoints
// ============================================================

// List all users (admin only).
// Returns: { users, total }
export const listUsers = (page = 1, limit = 20) =>
  api.get('/admin/users', { params: { page, limit } });

// Create a new product (admin only).
// Returns: { product }
export const createProduct = (product) =>
  api.post('/admin/products', product);

// Update a product (admin only).
// Returns: { product }
export const updateProduct = (id, product) =>
  api.put(`/admin/products/${id}`, product);

// Delete a product (admin only).
// Returns: { success }
export const deleteProduct = (id) =>
  api.delete(`/admin/products/${id}`);

// Import the Kaggle dataset (admin only) by uploading the .xlsx file directly.
// Accepts a File/Blob object and sends it as multipart/form-data.
// Returns: { products_imported, invoices_imported, message }
export const importDataset = (file) => {
  const formData = new FormData();
  formData.append('file', file);
  // Passing FormData makes axios automatically set Content-Type: multipart/form-data
  return api.post('/admin/products/import', formData);
};

// List all orders (admin only).
// Returns: { orders, total }
export const listAllOrders = (page = 1, limit = 20, status = '') =>
  api.get('/admin/orders', { params: { page, limit, status } });

// Update order status (admin only).
// Returns: { order }
export const updateOrderStatus = (id, status) =>
  api.put(`/admin/orders/${id}/status`, { status });

// Get ranking model status (admin only).
// Returns: { model_loaded, model_id, model_type, trained_at }
export const getModelStatus = () =>
  api.get('/admin/ranking/status');

// Train ranking model (admin only).
// Returns: { success, message, model_id }
export const trainModel = (modelType, datasetPath) =>
  api.post('/admin/ranking/train', { model_type: modelType, dataset_path: datasetPath });

export default api;
