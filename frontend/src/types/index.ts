export interface MetricQuery {
  query: string
  start: string
  end: string
  step?: number
  labels?: Record<string, string>
}

export interface MetricResult {
  metric: Record<string, string>
  values: [number, string][]
}

export interface MetricData {
  status: string
  data: MetricResult[]
}

export interface LogQuery {
  query: string
  start: string
  end: string
  limit?: number
  labels?: Record<string, string>
  regex?: string
}

export interface LogEntry {
  ts: string
  line: string
  labels: Record<string, string>
  stream: Record<string, string>
}

export interface LogQueryResult {
  status: string
  data: LogEntry[]
  total: number
}

export interface Device {
  id: string
  name: string
  type: string
  tier: string
  ip: string
  location: string
  status: string
  labels: Record<string, string>
  metadata: Record<string, string>
  created_at: string
  updated_at: string
}

export interface Connection {
  id: string
  source_id: string
  target_id: string
  source_port: string
  target_port: string
  bandwidth: string
  status: string
  labels: Record<string, string>
  created_at: string
}

export interface TopologyGraph {
  nodes: Device[]
  edges: Connection[]
  updated_at: string
}

export interface Alert {
  id: string
  name: string
  description: string
  severity: string
  status: string
  labels: Record<string, string>
  annotations: Record<string, string>
  starts_at: string
  ends_at: string
  updated_at: string
  generator_url: string
  fingerprint: string
}

export interface TroubleshootRequest {
  start_time: string
  end_time: string
  device_id?: string
  query?: string
  labels?: Record<string, string>
  auto_analyze?: boolean
}

export interface TroubleshootResult {
  problem_detected: boolean
  problem_type?: string
  severity?: string
  metrics: any[]
  logs: any[]
  topology: any[]
  root_cause?: any
  recommendations: any[]
  generated_at: string
}

export interface ChatMessage {
  role: 'user' | 'assistant'
  content: string
  timestamp: string
  type?: string
  confidence?: number
}