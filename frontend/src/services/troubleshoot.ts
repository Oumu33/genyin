import api from './api'
import type { TroubleshootRequest, TroubleshootResult } from '../types'

export const troubleshootApi = {
  analyze: (data: TroubleshootRequest) => api.post<TroubleshootResult>('/troubleshoot/analyze', data),

  rootCauseAnalysis: (data: TroubleshootRequest) => api.post('/troubleshoot/root-cause', data),

  autoFix: (data: any) => api.post('/troubleshoot/auto-fix', data),
}