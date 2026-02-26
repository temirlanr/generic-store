// src/index.js — Application entry point
// This file renders the root React component into the DOM.
// It wraps the App with BrowserRouter for client-side routing
// and AuthProvider for global authentication state.

import React from 'react';
import ReactDOM from 'react-dom/client';
import { BrowserRouter } from 'react-router-dom';
import App from './App';
import { AuthProvider } from './context/AuthContext';
import './App.css';

// Create a React root and render the application.
// StrictMode enables additional development warnings.
const root = ReactDOM.createRoot(document.getElementById('root'));
root.render(
  <React.StrictMode>
    {/* BrowserRouter enables client-side routing with the History API */}
    <BrowserRouter>
      {/* AuthProvider makes auth state available to all components */}
      <AuthProvider>
        <App />
      </AuthProvider>
    </BrowserRouter>
  </React.StrictMode>
);
