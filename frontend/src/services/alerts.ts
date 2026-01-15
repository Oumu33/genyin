import api from './api'

export const alertsApi = {
  list: (status?: string) => api.get('/alerts', { params: { status } }),

  get: (id: string) => api.get(`/alerts/${id}`),

  create: (data: any) => api.post('/alerts', data),

  update: (id: string, data: any) => api.put(`/alerts/${id}`, data),

  delete: (id: string) => api.delete(`/alerts/${id}`),
}