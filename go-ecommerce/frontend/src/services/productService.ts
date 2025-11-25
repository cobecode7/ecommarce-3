import api from './api';
import { Product, ApiResponse } from '../types';

export const productService = {
  async getAll(category?: string, minPrice?: number, maxPrice?: number): Promise<Product[]> {
    const params = new URLSearchParams();
    if (category) params.append('category', category);
    if (minPrice) params.append('min_price', minPrice.toString());
    if (maxPrice) params.append('max_price', maxPrice.toString());
    
    const response = await api.get<ApiResponse<Product[]>>(`/products?${params}`);
    return response.data.data || [];
  },

  async getById(id: number): Promise<Product> {
    const response = await api.get<ApiResponse<Product>>(`/products/${id}`);
    return response.data.data!;
  },

  async search(keyword: string): Promise<Product[]> {
    const response = await api.get<ApiResponse<Product[]>>(`/products/search?q=${keyword}`);
    return response.data.data || [];
  },
};
