import api from './api'
import type { LogQuery, LogQueryResult } from '../types'

export const logsApi = {
  query: (data: LogQuery) => api.post<LogQueryResult>('/logs/query', data),

  labels: (name: string) => api.get<{ status: string; data: string[] }>('/logs/labels', { params: { name } }),

  streams: (params: { match: string[]; start: string; end: string }) =>
    api.get('/logs/streams', { params }),
}