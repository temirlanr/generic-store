// src/components/Login.js — Login Page Component
// Provides a form for users to authenticate with email and password.
// On success, stores the JWT token and user data, then redirects to home.

import React, { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { login as loginApi } from '../services/api';

function Login() {
  // Form field state
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  // Error message state (shown when login fails)
  const [error, setError] = useState('');
  // Loading state to disable the button during API call
  const [loading, setLoading] = useState(false);

  // Auth context for storing login result
  const { login } = useAuth();
  // React Router hook for programmatic navigation
  const navigate = useNavigate();

  // handleSubmit is called when the form is submitted.
  // It sends credentials to the API and handles the response.
  const handleSubmit = async (e) => {
    e.preventDefault(); // Prevent default form submission (page reload)
    setError('');       // Clear any previous error
    setLoading(true);   // Show loading state

    try {
      // Call the login API endpoint
      const response = await loginApi(email, password);
      const { user, token } = response.data;

      // Store auth data in context (and localStorage via the context)
      login(user, token);

      // Redirect to the home page after successful login
      navigate('/');
    } catch (err) {
      // Show the error message from the API, or a generic message
      setError(
        err.response?.data?.error || 'Login failed. Please check your credentials.'
      );
    } finally {
      setLoading(false); // Re-enable the submit button
    }
  };

  return (
    <div className="form-container">
      <h2>Login</h2>

      {/* Display error message if login failed */}
      {error && <p className="error-message">{error}</p>}

      <form onSubmit={handleSubmit}>
        {/* Email input */}
        <div className="form-group">
          <label htmlFor="email">Email</label>
          <input
            id="email"
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder="Enter your email"
            required
          />
        </div>

        {/* Password input */}
        <div className="form-group">
          <label htmlFor="password">Password</label>
          <input
            id="password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder="Enter your password"
            required
          />
        </div>

        {/* Submit button — disabled while loading */}
        <button type="submit" className="btn btn-primary" disabled={loading}>
          {loading ? 'Logging in...' : 'Login'}
        </button>
      </form>

      {/* Link to registration page */}
      <p className="form-footer">
        Don't have an account? <Link to="/register">Register here</Link>
      </p>
    </div>
  );
}

export default Login;
