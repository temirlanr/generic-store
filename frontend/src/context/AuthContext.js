// src/context/AuthContext.js — Authentication Context
// This React context provides global authentication state to the entire app.
// It manages user login/logout, stores the JWT token, and persists
// the session in localStorage so users stay logged in across page refreshes.

import React, { createContext, useContext, useState, useEffect } from 'react';

// Create the context object. Components can subscribe to this context
// to access auth state (user, token) and actions (login, logout, register).
const AuthContext = createContext(null);

// AuthProvider wraps the application and provides auth state to all children.
// It initializes state from localStorage on mount.
export function AuthProvider({ children }) {
  // user holds the current user object (null if not logged in).
  // Initialize from localStorage to persist sessions.
  const [user, setUser] = useState(() => {
    const savedUser = localStorage.getItem('user');
    return savedUser ? JSON.parse(savedUser) : null;
  });

  // token holds the current JWT token string (null if not logged in).
  const [token, setToken] = useState(() => {
    return localStorage.getItem('token');
  });

  // loading tracks whether we're checking authentication status
  const [loading, setLoading] = useState(false);

  // Persist auth state to localStorage whenever it changes.
  // This ensures the session survives page refreshes.
  useEffect(() => {
    if (user && token) {
      localStorage.setItem('user', JSON.stringify(user));
      localStorage.setItem('token', token);
    } else {
      localStorage.removeItem('user');
      localStorage.removeItem('token');
    }
  }, [user, token]);

  // handleLogin is called after a successful login or registration API call.
  // It stores the user profile and JWT token in state and localStorage.
  const handleLogin = (userData, tokenString) => {
    setUser(userData);
    setToken(tokenString);
  };

  // handleLogout clears the auth state, effectively logging the user out.
  const handleLogout = () => {
    setUser(null);
    setToken(null);
    localStorage.removeItem('user');
    localStorage.removeItem('token');
  };

  // isAdmin returns true if the current user has the admin role.
  // Used for conditional rendering of admin-only UI elements.
  const isAdmin = () => {
    return user && user.role === 'admin';
  };

  // The context value contains all auth state and actions
  // that components might need.
  const value = {
    user,        // Current user object or null
    token,       // JWT token string or null
    loading,     // Whether auth check is in progress
    login: handleLogin,   // Function to set auth state after login
    logout: handleLogout, // Function to clear auth state
    isAdmin,     // Function to check admin role
  };

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  );
}

// useAuth is a custom hook that provides easy access to auth context.
// Usage in components: const { user, login, logout } = useAuth();
export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
}
