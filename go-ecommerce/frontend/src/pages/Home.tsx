import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import ProductCard from '../components/ProductCard';
import { productService } from '../services/productService';
import { Product } from '../types';
import Skeleton from 'react-loading-skeleton';
import 'react-loading-skeleton/dist/skeleton.css';

const Home: React.FC = () => {
  const [products, setProducts] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadProducts();
  }, []);

  const loadProducts = async () => {
    try {
      const data = await productService.getAll();
      setProducts(data.slice(0, 6));
      setLoading(false);
    } catch (error) {
      console.error('Error loading products:', error);
      setLoading(false);
    }
  };

  return (
    <div className="space-y-12">
      {/* Hero Section */}
      <div className="relative bg-gradient-to-r from-primary-600 via-purple-600 to-pink-600 text-white rounded-2xl p-12 md:p-16 overflow-hidden shadow-2xl">
        <div className="absolute inset-0 bg-black opacity-10"></div>
        <div className="absolute -top-24 -right-24 w-96 h-96 bg-white opacity-10 rounded-full blur-3xl"></div>
        <div className="absolute -bottom-24 -left-24 w-96 h-96 bg-white opacity-10 rounded-full blur-3xl"></div>
        
        <div className="relative z-10">
          <h1 className="text-4xl md:text-6xl font-bold mb-4 animate-fade-in">
            Welcome to Go E-Commerce
          </h1>
          <p className="text-xl md:text-2xl mb-8 text-white/90">
            Discover amazing products at unbeatable prices 🛍️
          </p>
          <Link
            to="/products"
            className="inline-flex items-center bg-white text-primary-600 px-8 py-4 rounded-lg font-bold hover:bg-gray-100 transform hover:scale-105 transition-all duration-200 shadow-xl hover:shadow-2xl"
          >
            <span>Shop Now</span>
            <svg className="w-5 h-5 ml-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 7l5 5m0 0l-5 5m5-5H6" />
            </svg>
          </Link>
        </div>
      </div>

      {/* Stats Section */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="bg-white rounded-xl p-6 shadow-lg text-center transform hover:scale-105 transition-transform">
          <div className="text-4xl mb-2">🚚</div>
          <h3 className="font-bold text-lg">Free Shipping</h3>
          <p className="text-gray-600 text-sm">On orders over $50</p>
        </div>
        <div className="bg-white rounded-xl p-6 shadow-lg text-center transform hover:scale-105 transition-transform">
          <div className="text-4xl mb-2">🔒</div>
          <h3 className="font-bold text-lg">Secure Payment</h3>
          <p className="text-gray-600 text-sm">100% protected</p>
        </div>
        <div className="bg-white rounded-xl p-6 shadow-lg text-center transform hover:scale-105 transition-transform">
          <div className="text-4xl mb-2">⚡</div>
          <h3 className="font-bold text-lg">Fast Delivery</h3>
          <p className="text-gray-600 text-sm">2-3 business days</p>
        </div>
      </div>

      {/* Featured Products */}
      <div>
        <div className="flex items-center justify-between mb-8">
          <h2 className="text-4xl font-bold text-gray-800">
            ✨ Featured Products
          </h2>
          <Link
            to="/products"
            className="text-primary-600 hover:text-primary-700 font-semibold flex items-center"
          >
            View All
            <svg className="w-5 h-5 ml-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
            </svg>
          </Link>
        </div>
        
        {loading ? (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {[1, 2, 3, 4, 5, 6].map((n) => (
              <div key={n} className="bg-white rounded-xl p-4 shadow-lg">
                <Skeleton height={200} />
                <Skeleton count={2} className="mt-4" />
                <Skeleton width={100} className="mt-2" />
              </div>
            ))}
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {products.map((product) => (
              <ProductCard key={product.id} product={product} />
            ))}
          </div>
        )}
      </div>
    </div>
  );
};

export default Home;
