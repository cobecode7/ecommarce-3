import React from 'react';
import { useNavigate } from 'react-router-dom';
import { useCartStore } from '../stores/cartStore';
import { orderService } from '../services/orderService';
import toast from 'react-hot-toast';

const Cart: React.FC = () => {
  const navigate = useNavigate();
  const { items, removeItem, updateQuantity, clearCart, getTotalPrice } = useCartStore();

  const handleCheckout = async () => {
    if (items.length === 0) {
      toast.error('Your cart is empty');
      return;
    }

    const loadingToast = toast.loading('Processing your order...');

    try {
      const orderItems = items.map(item => ({
        product_id: item.product.id,
        quantity: item.quantity,
      }));

      await orderService.create(orderItems);
      clearCart();
      toast.success('Order placed successfully! 🎉', { id: loadingToast });
      setTimeout(() => navigate('/orders'), 1000);
    } catch (error: any) {
      toast.error(error.response?.data?.error || 'Failed to place order', { id: loadingToast });
    }
  };

  const handleRemove = (productId: number, productName: string) => {
    removeItem(productId);
    toast.success(`${productName} removed from cart`);
  };

  if (items.length === 0) {
    return (
      <div className="max-w-4xl mx-auto">
        <h1 className="text-4xl font-bold mb-8 text-gray-800">Shopping Cart</h1>
        <div className="bg-white p-16 rounded-2xl shadow-xl text-center">
          <div className="text-6xl mb-6">🛒</div>
          <p className="text-2xl text-gray-600 mb-6">Your cart is empty</p>
          <button
            onClick={() => navigate('/products')}
            className="bg-gradient-to-r from-primary-600 to-primary-700 hover:from-primary-700 hover:to-primary-800 text-white px-8 py-4 rounded-lg font-semibold transform hover:scale-105 transition-all duration-200 shadow-lg"
          >
            Start Shopping
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="max-w-5xl mx-auto">
      <h1 className="text-4xl font-bold mb-8 text-gray-800">Shopping Cart 🛍️</h1>

      <div className="bg-white rounded-2xl shadow-xl p-6">
        <div className="space-y-4">
          {items.map((item) => (
            <div key={item.product.id} className="flex items-center border-b pb-6 last:border-b-0 hover:bg-gray-50 p-4 rounded-lg transition-colors">
              <img
                src={item.product.image_url}
                alt={item.product.name}
                className="w-28 h-28 object-cover rounded-lg shadow-md"
              />
              
              <div className="flex-1 ml-6">
                <h3 className="text-xl font-bold text-gray-800">{item.product.name}</h3>
                <p className="text-primary-600 font-semibold mt-1">${item.product.price.toFixed(2)}</p>
                <p className="text-sm text-gray-500 mt-1">{item.product.category}</p>
              </div>

              <div className="flex items-center space-x-6">
                <div className="flex items-center border-2 border-gray-200 rounded-lg overflow-hidden">
                  <button
                    onClick={() => updateQuantity(item.product.id, Math.max(1, item.quantity - 1))}
                    className="px-4 py-2 bg-gray-100 hover:bg-gray-200 transition-colors"
                  >
                    -
                  </button>
                  <input
                    type="number"
                    min="1"
                    max={item.product.stock}
                    value={item.quantity}
                    onChange={(e) => updateQuantity(item.product.id, Number(e.target.value))}
                    className="w-16 text-center font-semibold focus:outline-none"
                  />
                  <button
                    onClick={() => updateQuantity(item.product.id, Math.min(item.product.stock, item.quantity + 1))}
                    className="px-4 py-2 bg-gray-100 hover:bg-gray-200 transition-colors"
                  >
                    +
                  </button>
                </div>
                
                <p className="text-xl font-bold text-gray-800 w-28 text-right">
                  ${(item.product.price * item.quantity).toFixed(2)}
                </p>

                <button
                  onClick={() => handleRemove(item.product.id, item.product.name)}
                  className="text-red-500 hover:text-red-700 p-2 hover:bg-red-50 rounded-lg transition-colors"
                >
                  <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                  </svg>
                </button>
              </div>
            </div>
          ))}
        </div>

        <div className="mt-8 pt-6 border-t-2 border-gray-200">
          <div className="flex justify-between items-center mb-6">
            <span className="text-2xl font-bold text-gray-800">Total:</span>
            <span className="text-4xl font-bold text-transparent bg-clip-text bg-gradient-to-r from-primary-600 to-purple-600">
              ${getTotalPrice().toFixed(2)}
            </span>
          </div>

          <div className="flex space-x-4">
            <button
              onClick={() => navigate('/products')}
              className="flex-1 border-2 border-primary-600 text-primary-600 hover:bg-primary-50 py-4 rounded-lg font-semibold transform hover:scale-[1.02] transition-all duration-200"
            >
              Continue Shopping
            </button>
            <button
              onClick={handleCheckout}
              className="flex-1 bg-gradient-to-r from-primary-600 to-primary-700 hover:from-primary-700 hover:to-primary-800 text-white py-4 rounded-lg font-semibold transform hover:scale-[1.02] transition-all duration-200 shadow-lg hover:shadow-xl"
            >
              Checkout ({items.length} items)
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};

export default Cart;
