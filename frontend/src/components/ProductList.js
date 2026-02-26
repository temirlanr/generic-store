// src/components/ProductList.js — Product Catalog Page
// Displays a grid of products with search, pagination, and
// links to individual product detail pages.
// This is the main "storefront" page visible to all users.

import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { getProducts } from '../services/api';

function ProductList() {
  // Products data from the API
  const [products, setProducts] = useState([]);
  // Total product count for pagination
  const [total, setTotal] = useState(0);
  // Current page number
  const [page, setPage] = useState(1);
  // Number of products per page
  const [limit] = useState(12);
  // Search query entered by the user
  const [search, setSearch] = useState('');
  // Tracks the submitted search to distinguish typing from searching
  const [searchQuery, setSearchQuery] = useState('');
  // Loading state while fetching products
  const [loading, setLoading] = useState(true);

  // fetchProducts calls the API to load products.
  // It runs whenever page or searchQuery changes.
  useEffect(() => {
    const fetchProducts = async () => {
      setLoading(true);
      try {
        const response = await getProducts(page, limit, searchQuery);
        // Handle null/undefined products array from API
        setProducts(response.data.products || []);
        setTotal(response.data.total || 0);
      } catch (err) {
        console.error('Failed to fetch products:', err);
        setProducts([]);
      } finally {
        setLoading(false);
      }
    };

    fetchProducts();
  }, [page, limit, searchQuery]); // Re-run when these dependencies change

  // handleSearch triggers a search when the user clicks the search button.
  // It resets to page 1 because the total results may change.
  const handleSearch = (e) => {
    e.preventDefault();
    setPage(1);
    setSearchQuery(search);
  };

  // Calculate total pages for pagination
  const totalPages = Math.ceil(total / limit);

  return (
    <div>
      {/* Page header with product count */}
      <div className="page-header">
        <h1>Products</h1>
        <span>{total} products found</span>
      </div>

      {/* Search bar */}
      <form className="search-bar" onSubmit={handleSearch}>
        <input
          type="text"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Search products..."
        />
        <button type="submit">Search</button>
      </form>

      {/* Loading state */}
      {loading && <div className="loading">Loading products...</div>}

      {/* Empty state — shown when no products match the search */}
      {!loading && products.length === 0 && (
        <div className="empty-state">
          <h2>No Products Found</h2>
          <p>Try a different search term or check back later.</p>
        </div>
      )}

      {/* Product grid — responsive CSS grid layout */}
      {!loading && products.length > 0 && (
        <div className="product-grid">
          {products.map((product) => (
            // Each product links to its detail page
            <Link
              key={product.id}
              to={`/products/${product.id}`}
              className="product-card"
            >
              {/* Stock code (smaller, muted text) */}
              <div className="stock-code">SKU: {product.stock_code}</div>

              {/* Product description as the title */}
              <h3>{product.description || 'Unnamed Product'}</h3>

              {/* Price (prominently displayed) */}
              <div className="price">£{Number(product.price).toFixed(2)}</div>

              {/* Stock quantity info */}
              <div className="stock-info">
                {product.quantity > 0
                  ? `${product.quantity} in stock`
                  : 'Out of stock'}
              </div>
            </Link>
          ))}
        </div>
      )}

      {/* Pagination controls */}
      {totalPages > 1 && (
        <div className="pagination">
          {/* Previous page button */}
          <button
            onClick={() => setPage((p) => Math.max(1, p - 1))}
            disabled={page === 1}
          >
            Previous
          </button>

          {/* Page number buttons (show up to 5 pages around current) */}
          {Array.from({ length: Math.min(5, totalPages) }, (_, i) => {
            // Calculate which page numbers to show
            let pageNum;
            if (totalPages <= 5) {
              pageNum = i + 1;
            } else if (page <= 3) {
              pageNum = i + 1;
            } else if (page >= totalPages - 2) {
              pageNum = totalPages - 4 + i;
            } else {
              pageNum = page - 2 + i;
            }
            return (
              <button
                key={pageNum}
                className={page === pageNum ? 'active' : ''}
                onClick={() => setPage(pageNum)}
              >
                {pageNum}
              </button>
            );
          })}

          {/* Next page button */}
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

export default ProductList;
