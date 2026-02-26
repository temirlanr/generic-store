// src/components/ProductDetail.js — Product Detail Page
// Shows full details of a single product and allows users to
// add it to their shopping cart with a specified quantity.

import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { getProduct } from '../services/api';
import { useAuth } from '../context/AuthContext';

function ProductDetail() {
  // Get the product ID from the URL (e.g., /products/42 → id = "42")
  const { id } = useParams();
  const navigate = useNavigate();
  const { user } = useAuth();

  // Product data from the API
  const [product, setProduct] = useState(null);
  // Quantity the user wants to add to cart
  const [quantity, setQuantity] = useState(1);
  // Loading and error states
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  // Feedback message when item is added to cart
  const [addedToCart, setAddedToCart] = useState(false);

  // Fetch the product details when the component mounts
  // or when the ID in the URL changes.
  useEffect(() => {
    const fetchProduct = async () => {
      setLoading(true);
      try {
        const response = await getProduct(id);
        setProduct(response.data.product);
      } catch (err) {
        setError('Product not found');
      } finally {
        setLoading(false);
      }
    };

    fetchProduct();
  }, [id]);

  // addToCart stores the item in localStorage.
  // The Cart component reads from localStorage to display cart items.
  // In a production app, you might use a cart service or Redux store.
  const addToCart = () => {
    if (!user) {
      // Redirect to login if not authenticated
      navigate('/login');
      return;
    }

    // Read existing cart from localStorage (or start with empty array)
    const cart = JSON.parse(localStorage.getItem('cart') || '[]');

    // Check if this product is already in the cart
    const existingIndex = cart.findIndex((item) => item.product_id === product.id);

    if (existingIndex >= 0) {
      // Update quantity if product already in cart
      cart[existingIndex].quantity += quantity;
    } else {
      // Add new item to cart
      cart.push({
        product_id: product.id,
        stock_code: product.stock_code,
        description: product.description,
        price: product.price,
        quantity: quantity,
      });
    }

    // Save updated cart back to localStorage
    localStorage.setItem('cart', JSON.stringify(cart));

    // Show feedback to user
    setAddedToCart(true);
    setTimeout(() => setAddedToCart(false), 2000); // Hide after 2 seconds
  };

  // Show loading spinner
  if (loading) {
    return <div className="loading">Loading product...</div>;
  }

  // Show error if product not found
  if (error || !product) {
    return (
      <div className="empty-state">
        <h2>Product Not Found</h2>
        <p>{error || 'The requested product does not exist.'}</p>
        <button className="btn btn-primary" onClick={() => navigate('/')}>
          Back to Products
        </button>
      </div>
    );
  }

  return (
    <div className="product-detail">
      {/* Product title */}
      <h1>{product.description || 'Unnamed Product'}</h1>

      {/* Price */}
      <div className="price">£{Number(product.price).toFixed(2)}</div>

      {/* Product info rows */}
      <div className="info-row">
        <span>Stock Code</span>
        <span>{product.stock_code}</span>
      </div>
      <div className="info-row">
        <span>Category</span>
        <span>{product.category || 'General'}</span>
      </div>
      <div className="info-row">
        <span>Available Stock</span>
        <span>{product.quantity > 0 ? product.quantity : 'Out of stock'}</span>
      </div>

      {/* Add to cart section */}
      <div className="actions">
        {/* Quantity selector */}
        <div className="quantity-input">
          <label>Qty:</label>
          <input
            type="number"
            min="1"
            max={product.quantity || 99}
            value={quantity}
            onChange={(e) => setQuantity(Math.max(1, parseInt(e.target.value) || 1))}
          />
        </div>

        {/* Add to cart button */}
        <button
          className="btn btn-success"
          onClick={addToCart}
          disabled={product.quantity <= 0}
        >
          {product.quantity > 0 ? 'Add to Cart' : 'Out of Stock'}
        </button>
      </div>

      {/* Cart feedback message */}
      {addedToCart && (
        <p style={{ color: '#27ae60', marginTop: '10px' }}>
          Added to cart! <a href="/cart">View Cart</a>
        </p>
      )}

      {/* Back button */}
      <div className="mt-20">
        <button className="btn btn-primary" onClick={() => navigate('/')}>
          Back to Products
        </button>
      </div>
    </div>
  );
}

export default ProductDetail;
