import api from './api';
import { Order, ApiResponse } from '../types';

export const orderService = {
  async create(items: { product_id: number; quantity: number }[]): Promise<Order> {
    const response = await api.post<ApiResponse<Order>>('/orders', { items });
    return response.data.data!;
  },

  async getMyOrders(): Promise<Order[]> {
    const response = await api.get<ApiResponse<Order[]>>('/orders');
    return response.data.data || [];
  },

  async getById(id: number): Promise<Order> {
    const response = await api.get<ApiResponse<Order>>(`/orders/${id}`);
    return response.data.data!;
  },
};
