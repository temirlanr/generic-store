// src/components/OrderHistory.js — Order History Page
// Displays the authenticated user's past orders with their status,
// items, and totals. Users can only see their own orders.

import React, { useState, useEffect } from 'react';
import { getOrders } from '../services/api';

function OrderHistory() {
  // Orders fetched from the API
  const [orders, setOrders] = useState([]);
  // Total orders for pagination
  const [total, setTotal] = useState(0);
  // Current page
  const [page, setPage] = useState(1);
  const [limit] = useState(10);
  // Loading state
  const [loading, setLoading] = useState(true);

  // Fetch the user's orders when the component mounts or page changes
  useEffect(() => {
    const fetchOrders = async () => {
      setLoading(true);
      try {
        const response = await getOrders(page, limit);
        setOrders(response.data.orders || []);
        setTotal(response.data.total || 0);
      } catch (err) {
        console.error('Failed to fetch orders:', err);
      } finally {
        setLoading(false);
      }
    };

    fetchOrders();
  }, [page, limit]);

  // Calculate total pages for pagination
  const totalPages = Math.ceil(total / limit);

  if (loading) {
    return <div className="loading">Loading orders...</div>;
  }

  // No orders state
  if (orders.length === 0) {
    return (
      <div className="empty-state">
        <h2>No Orders Yet</h2>
        <p>Your order history will appear here after you place an order.</p>
      </div>
    );
  }

  return (
    <div>
      <h1 className="mb-20">My Orders</h1>

      {/* Orders list */}
      <div className="order-list">
        {orders.map((order) => (
          <div key={order.id} className="order-card">
            {/* Order header with ID and status badge */}
            <div className="order-header">
              <h3>Order #{order.id}</h3>
              <span className={`status-badge status-${order.status}`}>
                {order.status}
              </span>
            </div>

            {/* Order metadata */}
            <p style={{ color: '#777', marginBottom: '10px' }}>
              Placed: {new Date(order.created_at).toLocaleDateString()} |
              Total: £{Number(order.total).toFixed(2)}
            </p>

            {/* Order items table */}
            {order.items && order.items.length > 0 && (
              <table className="admin-table">
                <thead>
                  <tr>
                    <th>Product</th>
                    <th>Qty</th>
                    <th>Price</th>
                    <th>Subtotal</th>
                  </tr>
                </thead>
                <tbody>
                  {order.items.map((item) => (
                    <tr key={item.id}>
                      <td>{item.description}</td>
                      <td>{item.quantity}</td>
                      <td>£{Number(item.price).toFixed(2)}</td>
                      <td>£{(item.price * item.quantity).toFixed(2)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        ))}
      </div>

      {/* Pagination */}
      {totalPages > 1 && (
        <div className="pagination">
          <button
            onClick={() => setPage((p) => Math.max(1, p - 1))}
            disabled={page === 1}
          >
            Previous
          </button>
          <span style={{ padding: '8px 14px' }}>
            Page {page} of {totalPages}
          </span>
          <button
            onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
            disabled={page === totalPages}
          >
            Next
          </button>
        </div>
      )}
    </div>
  );
}

export default OrderHistory;
