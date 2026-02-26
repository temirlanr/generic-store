// src/components/Navbar.js — Navigation Bar Component
// Renders the top navigation bar with links that adapt based on
// the user's authentication status and role.
// - Not logged in: shows Login and Register links
// - Logged in as user: shows Products, Cart, Orders, and Logout
// - Logged in as admin: additionally shows Admin Panel link

import React from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

function Navbar() {
  // Access auth state from the global context
  const { user, logout, isAdmin } = useAuth();

  return (
    <nav className="navbar">
      {/* Brand/logo link — always goes to home (product list) */}
      <Link to="/" className="navbar-brand">
        Generic Store
      </Link>

      {/* Navigation links — different for logged-in vs anonymous users */}
      <div className="navbar-links">
        {/* Products link is always visible */}
        <Link to="/">Products</Link>

        {user ? (
          <>
            {/* Show these links only when logged in */}
            <Link to="/cart">Cart</Link>
            <Link to="/orders">My Orders</Link>

            {/* Admin panel link — only visible to admins */}
            {isAdmin() && <Link to="/admin">Admin Panel</Link>}

            {/* Display the user's name and role */}
            <span style={{ color: '#bdc3c7', fontSize: '0.85rem' }}>
              {user.name} ({user.role})
            </span>

            {/* Logout button clears auth state and redirects */}
            <button onClick={logout}>Logout</button>
          </>
        ) : (
          <>
            {/* Show login/register links when not authenticated */}
            <Link to="/login">Login</Link>
            <Link to="/register">Register</Link>
          </>
        )}
      </div>
    </nav>
  );
}

export default Navbar;
