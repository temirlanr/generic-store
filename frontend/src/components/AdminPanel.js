// src/components/AdminPanel.js — Admin Dashboard
// Provides administrative features only accessible to users with the "admin" role:
// - Dataset import: parse and load the Kaggle .xlsx file into the database
// - Product management: view product count
// - Order management: view and update all orders across all users
// - Ranking model status: check the Learning-to-Rank model status (placeholder)
// - User management: view registered users

import React, { useState, useEffect } from 'react';
import {
  importDataset,
  listAllOrders,
  updateOrderStatus,
  listUsers,
  getModelStatus,
  getProducts,
} from '../services/api';

function AdminPanel() {
  // --- Dataset Import State ---
  const [selectedFile, setSelectedFile] = useState(null); // Selected .xlsx file
  const [importResult, setImportResult] = useState(null); // Import result message
  const [importLoading, setImportLoading] = useState(false); // Import in progress

  // --- Orders State ---
  const [orders, setOrders] = useState([]);
  const [ordersLoading, setOrdersLoading] = useState(true);

  // --- Users State ---
  const [users, setUsers] = useState([]);
  const [usersLoading, setUsersLoading] = useState(true);

  // --- Model Status State ---
  const [modelStatus, setModelStatus] = useState(null);

  // --- Product Count ---
  const [productCount, setProductCount] = useState(0);

  // Fetch initial data when the component mounts
  useEffect(() => {
    fetchOrders();
    fetchUsers();
    fetchModelStatus();
    fetchProductCount();
  }, []);

  // fetchOrders loads all orders (across all users) for the admin view
  const fetchOrders = async () => {
    setOrdersLoading(true);
    try {
      const response = await listAllOrders(1, 50);
      setOrders(response.data.orders || []);
    } catch (err) {
      console.error('Failed to fetch orders:', err);
    } finally {
      setOrdersLoading(false);
    }
  };

  // fetchUsers loads all registered users
  const fetchUsers = async () => {
    setUsersLoading(true);
    try {
      const response = await listUsers(1, 50);
      setUsers(response.data.users || []);
    } catch (err) {
      console.error('Failed to fetch users:', err);
    } finally {
      setUsersLoading(false);
    }
  };

  // fetchModelStatus checks the current ranking model state
  const fetchModelStatus = async () => {
    try {
      const response = await getModelStatus();
      setModelStatus(response.data);
    } catch (err) {
      console.error('Failed to fetch model status:', err);
    }
  };

  // fetchProductCount gets the total number of products
  const fetchProductCount = async () => {
    try {
      const response = await getProducts(1, 1);
      setProductCount(response.data.total || 0);
    } catch (err) {
      console.error('Failed to fetch product count:', err);
    }
  };

  // handleImport uploads the selected .xlsx file to the API.
  const handleImport = async (e) => {
    e.preventDefault();
    if (!selectedFile) return;
    setImportLoading(true);
    setImportResult(null);

    try {
      const response = await importDataset(selectedFile);
      setImportResult({
        success: true,
        message: `Imported ${response.data.products_imported} products and ${response.data.invoices_imported} invoices.`,
      });
      // Refresh product count after a successful import
      fetchProductCount();
    } catch (err) {
      setImportResult({
        success: false,
        message: err.response?.data?.error || 'Import failed',
      });
    } finally {
      setImportLoading(false);
    }
  };

  // handleStatusChange updates an order's status
  const handleStatusChange = async (orderId, newStatus) => {
    try {
      await updateOrderStatus(orderId, newStatus);
      fetchOrders(); // Refresh the orders list
    } catch (err) {
      console.error('Failed to update order status:', err);
    }
  };

  return (
    <div className="admin-panel">
      <h1>Admin Panel</h1>

      {/* ============================================================
          Section 1: Dataset Import
          Allows admin to import the Kaggle retail dataset from an .xlsx file
          ============================================================ */}
      <div className="admin-section">
        <h2>Import Dataset</h2>
        <p style={{ color: '#777', marginBottom: '15px' }}>
          Import the Kaggle Online Retail dataset (.xlsx file).
          Upload the .xlsx file from your computer.
        </p>
        <form onSubmit={handleImport} style={{ display: 'flex', gap: '10px', alignItems: 'center' }}>
          <input
            type="file"
            accept=".xlsx"
            onChange={(e) => setSelectedFile(e.target.files[0] || null)}
            style={{ flex: 1, padding: '10px', border: '1px solid #ddd', borderRadius: '4px' }}
          />
          <button
            type="submit"
            className="btn btn-primary"
            disabled={importLoading || !selectedFile}
          >
            {importLoading ? 'Importing...' : 'Import'}
          </button>
        </form>

        {/* Import result feedback */}
        {importResult && (
          <p style={{
            marginTop: '10px',
            color: importResult.success ? '#27ae60' : '#e74c3c'
          }}>
            {importResult.message}
          </p>
        )}
      </div>

      {/* ============================================================
          Section 2: Overview Statistics
          ============================================================ */}
      <div className="admin-section">
        <h2>Store Overview</h2>
        <div style={{ display: 'flex', gap: '30px' }}>
          <div>
            <strong>Products:</strong> {productCount}
          </div>
          <div>
            <strong>Orders:</strong> {orders.length}
          </div>
          <div>
            <strong>Users:</strong> {users.length}
          </div>
          <div>
            <strong>Ranking Model:</strong>{' '}
            {modelStatus?.model_loaded ? 'Loaded' : 'Not loaded (placeholder)'}
          </div>
        </div>
      </div>

      {/* ============================================================
          Section 3: Order Management
          View all orders and change their statuses
          ============================================================ */}
      <div className="admin-section">
        <h2>All Orders</h2>
        {ordersLoading ? (
          <p>Loading orders...</p>
        ) : orders.length === 0 ? (
          <p style={{ color: '#999' }}>No orders yet.</p>
        ) : (
          <table className="admin-table">
            <thead>
              <tr>
                <th>Order #</th>
                <th>User ID</th>
                <th>Status</th>
                <th>Total</th>
                <th>Date</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {orders.map((order) => (
                <tr key={order.id}>
                  <td>#{order.id}</td>
                  <td>{order.user_id}</td>
                  <td>
                    <span className={`status-badge status-${order.status}`}>
                      {order.status}
                    </span>
                  </td>
                  <td>£{Number(order.total).toFixed(2)}</td>
                  <td>{new Date(order.created_at).toLocaleDateString()}</td>
                  <td>
                    {/* Status change dropdown */}
                    <select
                      value={order.status}
                      onChange={(e) => handleStatusChange(order.id, e.target.value)}
                      style={{ padding: '4px', borderRadius: '4px' }}
                    >
                      <option value="pending">Pending</option>
                      <option value="confirmed">Confirmed</option>
                      <option value="shipped">Shipped</option>
                      <option value="delivered">Delivered</option>
                      <option value="cancelled">Cancelled</option>
                    </select>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {/* ============================================================
          Section 4: User Management
          View all registered users
          ============================================================ */}
      <div className="admin-section">
        <h2>Registered Users</h2>
        {usersLoading ? (
          <p>Loading users...</p>
        ) : (
          <table className="admin-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>Name</th>
                <th>Email</th>
                <th>Role</th>
                <th>Joined</th>
              </tr>
            </thead>
            <tbody>
              {users.map((user) => (
                <tr key={user.id}>
                  <td>{user.id}</td>
                  <td>{user.name}</td>
                  <td>{user.email}</td>
                  <td>
                    <span className={`status-badge ${user.role === 'admin' ? 'status-confirmed' : 'status-pending'}`}>
                      {user.role}
                    </span>
                  </td>
                  <td>{new Date(user.created_at).toLocaleDateString()}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {/* ============================================================
          Section 5: Ranking Model (Placeholder)
          Shows current model status and placeholder for future LTR
          ============================================================ */}
      <div className="admin-section">
        <h2>Learning-to-Rank Model</h2>
        <p style={{ color: '#999', marginBottom: '10px' }}>
          This section is a placeholder for the future Learning-to-Rank integration.
          The model will help rank search results by predicted relevance.
        </p>
        {modelStatus && (
          <div>
            <p><strong>Model Loaded:</strong> {modelStatus.model_loaded ? 'Yes' : 'No'}</p>
            <p><strong>Model Type:</strong> {modelStatus.model_type || 'None'}</p>
            <p><strong>Model ID:</strong> {modelStatus.model_id || 'N/A'}</p>
          </div>
        )}
      </div>
    </div>
  );
}

export default AdminPanel;
