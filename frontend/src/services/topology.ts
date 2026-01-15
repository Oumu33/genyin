import api from './api'

export const topologyApi = {
  getGraph: () => api.get('/topology/graph'),

  getDevices: () => api.get('/topology/devices'),

  getConnections: () => api.get('/topology/connections'),

  discover: (data: any) => api.post('/topology/discover', data),
}