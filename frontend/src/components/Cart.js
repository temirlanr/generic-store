// src/components/Cart.js — Shopping Cart Page
// Displays items the user has added to their cart (stored in localStorage).
// Allows quantity changes, item removal, and proceeding to checkout
// (which creates an order via the API).

import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { createOrder } from '../services/api';

function Cart() {
  // Cart items loaded from localStorage
  const [cartItems, setCartItems] = useState([]);
  // Loading state for checkout
  const [loading, setLoading] = useState(false);
  // Error message from checkout attempt
  const [error, setError] = useState('');
  const navigate = useNavigate();

  // Load cart items from localStorage when component mounts
  useEffect(() => {
    const savedCart = JSON.parse(localStorage.getItem('cart') || '[]');
    setCartItems(savedCart);
  }, []);

  // saveCart persists the cart to localStorage and updates state.
  const saveCart = (items) => {
    setCartItems(items);
    localStorage.setItem('cart', JSON.stringify(items));
  };

  // updateQuantity changes the quantity of a specific cart item.
  const updateQuantity = (index, newQuantity) => {
    const updated = [...cartItems];
    updated[index].quantity = Math.max(1, newQuantity); // Minimum quantity is 1
    saveCart(updated);
  };

  // removeItem removes a product from the cart by its index.
  const removeItem = (index) => {
    const updated = cartItems.filter((_, i) => i !== index);
    saveCart(updated);
  };

  // calculateTotal computes the sum of (price × quantity) for all items.
  const calculateTotal = () => {
    return cartItems.reduce(
      (sum, item) => sum + item.price * item.quantity,
      0
    );
  };

  // handleCheckout sends the cart items to the order API to create an order.
  // On success, clears the cart and redirects to the order history.
  const handleCheckout = async () => {
    setLoading(true);
    setError('');

    try {
      // Convert cart items to the format expected by the API
      const orderItems = cartItems.map((item) => ({
        product_id: item.product_id,
        quantity: item.quantity,
      }));

      // Call the Order API to create the order
      await createOrder(orderItems);

      // Clear the cart after successful order
      localStorage.removeItem('cart');
      setCartItems([]);

      // Redirect to order history
      navigate('/orders');
    } catch (err) {
      setError(
        err.response?.data?.error || 'Failed to place order. Please try again.'
      );
    } finally {
      setLoading(false);
    }
  };

  // Empty cart state
  if (cartItems.length === 0) {
    return (
      <div className="cart-container">
        <div className="empty-state">
          <h2>Your Cart is Empty</h2>
          <p>Browse our products and add items to your cart.</p>
          <button className="btn btn-primary mt-20" onClick={() => navigate('/')}>
            Browse Products
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="cart-container">
      <h1 className="mb-20">Shopping Cart</h1>

      {/* Display any checkout errors */}
      {error && <p className="error-message">{error}</p>}

      {/* Cart items list */}
      {cartItems.map((item, index) => (
        <div key={index} className="cart-item">
          {/* Item info: description and price */}
          <div className="item-info">
            <h3>{item.description || 'Product'}</h3>
            <p>SKU: {item.stock_code} | £{Number(item.price).toFixed(2)} each</p>
          </div>

          {/* Quantity controls and remove button */}
          <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
            <div className="quantity-input">
              <input
                type="number"
                min="1"
                value={item.quantity}
                onChange={(e) => updateQuantity(index, parseInt(e.target.value) || 1)}
              />
            </div>

            {/* Line total for this item */}
            <span style={{ fontWeight: 'bold', minWidth: '80px' }}>
              £{(item.price * item.quantity).toFixed(2)}
            </span>

            {/* Remove button */}
            <button
              className="btn btn-danger btn-small"
              onClick={() => removeItem(index)}
            >
              Remove
            </button>
          </div>
        </div>
      ))}

      {/* Cart summary with total and checkout button */}
      <div className="cart-summary">
        <h2>Total: £{calculateTotal().toFixed(2)}</h2>
        <button
          className="btn btn-success mt-10"
          onClick={handleCheckout}
          disabled={loading}
        >
          {loading ? 'Placing Order...' : 'Proceed to Checkout'}
        </button>
      </div>
    </div>
  );
}

export default Cart;
