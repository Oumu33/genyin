# Genyin 使用示例

## 1. 自然语言查询

### 查询 CPU 使用率
```bash
curl -X POST http://localhost:8080/api/v1/iflow/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "查询 CPU 使用率"
  }'
```

**响应示例：**
```json
{
  "message": "根据最近 1 小时的数据分析，CPU 使用率平均为 65.5%，当前值为 72.3%，处于正常范围内。",
  "type": "analysis",
  "confidence": 0.85,
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### 查询错误日志
```bash
curl -X POST http://localhost:8080/api/v1/iflow/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "查询最近 1 小时的错误日志"
  }'
```

### 查询网络拓扑
```bash
curl -X POST http://localhost:8080/api/v1/iflow/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "显示网络拓扑"
  }'
```

## 2. 智能分析

### 根因分析
```bash
curl -X POST http://localhost:8080/api/v1/analysis/question \
  -H "Content-Type: application/json" \
  -d '{
    "question": "为什么系统响应变慢了？",
    "start_time": "2h",
    "end_time": "now"
  }'
```

**响应示例：**
```json
{
  "question": "为什么系统响应变慢了？",
  "answer": "根据分析，系统响应变慢的原因是数据库连接池耗尽。根因：数据库连接数达到最大值。置信度：85%。",
  "datasources": ["grafana-app", "grafana-hardware"],
  "metrics": [
    {
      "query": "db_connections",
      "anomaly": true,
      "value": 95.5,
      "threshold": 80.0,
      "trend": "up",
      "source": "grafana-app"
    }
  ],
  "logs": [
    {
      "query": "{level=\"error\"}",
      "error_count": 23,
      "top_errors": ["Connection timeout", "Pool exhausted"],
      "source": "grafana-app"
    }
  ],
  "root_cause": {
    "device_id": "db-001",
    "device_name": "Primary Database",
    "problem": "数据库连接池耗尽",
    "evidence": [
      "连接数达到 95.5% 超过阈值 80%",
      "检测到 23 个连接超时错误"
    ],
    "confidence": 0.85,
    "affected_count": 5
  },
  "confidence": 0.85
}
```

### 性能分析
```bash
curl -X POST http://localhost:8080/api/v1/analysis/question \
  -H "Content-Type: application/json" \
  -d '{
    "question": "分析 device-001 的性能问题",
    "start_time": "1h",
    "end_time": "now",
    "device_id": "device-001"
  }'
```

## 3. 多数据源查询

### 查询所有数据源
```bash
curl -X POST http://localhost:8080/api/v1/datasources/query-all \
  -H "Content-Type: application/json" \
  -d '{
    "query": "cpu_usage",
    "type": "metrics",
    "start_time": "1h",
    "end_time": "now"
  }'
```

**响应示例：**
```json
[
  {
    "success": true,
    "data": {...},
    "source": "grafana-app"
  },
  {
    "success": true,
    "data": {...},
    "source": "grafana-hardware"
  },
  {
    "success": true,
    "data": {...},
    "source": "vmauth"
  }
]
```

### 查询特定数据源
```bash
curl -X POST http://localhost:8080/api/v1/datasources/query \
  -H "Content-Type: application/json" \
  -d '{
    "datasource": "grafana-hardware",
    "query": "network_traffic",
    "type": "metrics",
    "start_time": "1h",
    "end_time": "now"
  }'
```

## 4. 流式聊天

```bash
curl -X POST http://localhost:8080/api/v1/iflow/chat/stream \
  -H "Content-Type: application/json" \
  -d '{
    "message": "详细分析一下系统的整体健康状况"
  }'
```

## 5. 导出分析结果

```bash
curl -X POST "http://localhost:8080/api/v1/iflow/export?format=markdown" \
  -H "Content-Type: application/json" \
  -d '{
    "question": "生成系统健康报告",
    "start_time": "24h",
    "end_time": "now"
  }' \
  -o report.md
```

## 6. 获取数据源状态

```bash
curl -X GET http://localhost:8080/api/v1/datasources/status
```

**响应示例：**
```json
{
  "grafana-app": {
    "enabled": true,
    "url": "http://localhost:3001",
    "type": "grafana"
  },
  "grafana-hardware": {
    "enabled": true,
    "url": "http://localhost:3002",
    "type": "grafana"
  },
  "vmauth": {
    "enabled": true,
    "url": "http://localhost:8429",
    "type": "vmauth"
  }
}
```

## 7. 获取聊天历史

```bash
curl -X GET "http://localhost:8080/api/v1/iflow/history?limit=10"
```

## 常见问题示例

### Q: 系统为什么这么慢？
```bash
curl -X POST http://localhost:8080/api/v1/iflow/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "系统为什么这么慢？"}'
```

### Q: 有哪些设备离线了？
```bash
curl -X POST http://localhost:8080/api/v1/iflow/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "有哪些设备离线了？"}'
```

### Q: 分析网络问题
```bash
curl -X POST http://localhost:8080/api/v1/iflow/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "分析网络问题"}'
```

### Q: 给出优化建议
```bash
curl -X POST http://localhost:8080/api/v1/iflow/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "给出优化建议"}'
```

## 注意事项

1. 确保所有数据源都已正确配置
2. 时间格式支持：`1h`, `24h`, `now`, 或 ISO 8601 格式
3. 查询语句遵循各数据源的查询语言（PromQL, LogQL 等）
4. 流式聊天需要支持 SSE 的客户端