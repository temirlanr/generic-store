// src/App.js — Main application component
// Defines the top-level layout and client-side routing.
// Routes are organized by access level: public, authenticated, and admin.

import React from 'react';
import { Routes, Route, Navigate } from 'react-router-dom';
import { useAuth } from './context/AuthContext';

// Import page components
import Navbar from './components/Navbar';
import Login from './components/Login';
import Register from './components/Register';
import ProductList from './components/ProductList';
import ProductDetail from './components/ProductDetail';
import Cart from './components/Cart';
import OrderHistory from './components/OrderHistory';
import AdminPanel from './components/AdminPanel';

// ProtectedRoute wraps routes that require authentication.
// If the user is not logged in, they are redirected to the login page.
function ProtectedRoute({ children }) {
  const { user } = useAuth();
  if (!user) {
    return <Navigate to="/login" replace />;
  }
  return children;
}

// AdminRoute wraps routes that require admin access.
// If the user is not an admin, they are redirected to the home page.
function AdminRoute({ children }) {
  const { user } = useAuth();
  if (!user) {
    return <Navigate to="/login" replace />;
  }
  if (user.role !== 'admin') {
    return <Navigate to="/" replace />;
  }
  return children;
}

// App is the root component that defines the application layout and routes.
function App() {
  return (
    <div className="app">
      {/* Navbar is displayed on every page */}
      <Navbar />

      {/* Main content area with route definitions */}
      <main className="main-content">
        <Routes>
          {/* Public routes — accessible without authentication */}
          <Route path="/" element={<ProductList />} />
          <Route path="/login" element={<Login />} />
          <Route path="/register" element={<Register />} />
          <Route path="/products/:id" element={<ProductDetail />} />

          {/* Protected routes — require authentication */}
          <Route path="/cart" element={
            <ProtectedRoute><Cart /></ProtectedRoute>
          } />
          <Route path="/orders" element={
            <ProtectedRoute><OrderHistory /></ProtectedRoute>
          } />

          {/* Admin routes — require admin role */}
          <Route path="/admin" element={
            <AdminRoute><AdminPanel /></AdminRoute>
          } />

          {/* Catch-all: redirect unknown paths to home */}
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </main>
    </div>
  );
}

export default App;
