import React, { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useCartStore } from '../stores/cartStore';
import { authService } from '../services/authService';

const Navbar: React.FC = () => {
  const navigate = useNavigate();
  const { getTotalItems } = useCartStore();
  const [isMenuOpen, setIsMenuOpen] = useState(false);
  const isAuth = authService.isAuthenticated();
  const user = authService.getCurrentUser();

  const handleLogout = () => {
    authService.logout();
    navigate('/login');
  };

  return (
    <nav className="bg-primary-600 text-white shadow-lg">
      <div className="container mx-auto px-4">
        <div className="flex justify-between items-center h-16">
          <Link to="/" className="text-2xl font-bold">
            🛒 Go E-Commerce
          </Link>

          <div className="hidden md:flex items-center space-x-6">
            <Link to="/" className="hover:text-primary-200">Home</Link>
            <Link to="/products" className="hover:text-primary-200">Products</Link>
            
            {isAuth ? (
              <>
                <Link to="/orders" className="hover:text-primary-200">My Orders</Link>
                <Link to="/cart" className="hover:text-primary-200 relative">
                  Cart
                  {getTotalItems() > 0 && (
                    <span className="absolute -top-2 -right-2 bg-red-500 text-white rounded-full w-5 h-5 flex items-center justify-center text-xs">
                      {getTotalItems()}
                    </span>
                  )}
                </Link>
                <span className="text-primary-200">Hi, {user?.name}</span>
                <button
                  onClick={handleLogout}
                  className="bg-primary-700 hover:bg-primary-800 px-4 py-2 rounded"
                >
                  Logout
                </button>
              </>
            ) : (
              <>
                <Link to="/login" className="hover:text-primary-200">Login</Link>
                <Link to="/register" className="bg-primary-700 hover:bg-primary-800 px-4 py-2 rounded">
                  Register
                </Link>
              </>
            )}
          </div>

          <button
            className="md:hidden"
            onClick={() => setIsMenuOpen(!isMenuOpen)}
          >
            ☰
          </button>
        </div>

        {isMenuOpen && (
          <div className="md:hidden pb-4">
            <Link to="/" className="block py-2 hover:text-primary-200">Home</Link>
            <Link to="/products" className="block py-2 hover:text-primary-200">Products</Link>
            {isAuth ? (
              <>
                <Link to="/orders" className="block py-2 hover:text-primary-200">My Orders</Link>
                <Link to="/cart" className="block py-2 hover:text-primary-200">Cart ({getTotalItems()})</Link>
                <button onClick={handleLogout} className="block py-2 hover:text-primary-200">
                  Logout
                </button>
              </>
            ) : (
              <>
                <Link to="/login" className="block py-2 hover:text-primary-200">Login</Link>
                <Link to="/register" className="block py-2 hover:text-primary-200">Register</Link>
              </>
            )}
          </div>
        )}
      </div>
    </nav>
  );
};

export default Navbar;
