import api from './api'
import type { MetricQuery, MetricData } from '../types'

export const metricsApi = {
  query: (data: MetricQuery) => api.post<MetricData>('/metrics/query', data),

  queryRange: (data: MetricQuery) => api.post<MetricData>('/metrics/query_range', data),

  labels: (name: string) => api.get<{ status: string; data: string[] }>('/metrics/labels', { params: { name } }),

  series: (params: { match: string[]; start: string; end: string }) =>
    api.get('/metrics/series', { params }),

  analyze: (data: any) => api.post('/metrics/analyze', data),
}