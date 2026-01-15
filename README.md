# Genyin - 企业级可观测性智能分析平台

一个基于多数据源（Grafana + VictoriaMetrics）的智能可观测性平台，集成 iFlow CLI 实现自然语言交互和智能根因分析。

## 核心特性

### 🎯 多数据源集成
- **Grafana 实例 1**: Loki + Grafana + Tempo + Mimir + Pyroscope（应用监控）
- **Grafana 实例 2**: Monitoring-deployment（硬件监控 + 拓扑）
- **VictoriaMetrics vmauth**: 高性能时序数据查询接口

### 🤖 智能分析引擎
- Metrics + Logs + Topology 三维联动分析
- 智能根因定位
- 异常检测和趋势分析
- 自动生成分析报告

### 💬 iFlow CLI 集成
- 自然语言交互
- 智能问题解析
- 自动调用多数据源 API
- 实时流式响应

## 技术栈

### 后端
- **语言**: Go 1.21+
- **框架**: Gin
- **数据源**: Grafana API, VictoriaMetrics API

### 前端
- **框架**: React 18 + TypeScript
- **构建工具**: Vite
- **UI 组件**: Ant Design
- **图表库**: ECharts

## 快速开始

### 前置要求
- Go 1.21+
- Node.js 18+
- 已运行的 Grafana 实例（可选）

### 配置数据源

编辑 `backend/configs/config.yaml`：

```yaml
datasources:
  grafana-app:
    type: grafana
    url: http://your-grafana-app:3001
    api_key: "your-api-key"
    enabled: true

  grafana-hardware:
    type: grafana
    url: http://your-grafana-hardware:3002
    api_key: "your-api-key"
    enabled: true

  victoria-metrics-vmauth:
    type: victoria-metrics
    url: http://your-vmauth:8429
    enabled: true
```

### 启动服务

```bash
# 后端
cd backend
go mod download
go run cmd/main.go

# 前端
cd frontend
npm install
npm run dev
```

### 访问平台
- 前端界面: http://localhost:3000
- 后端 API: http://localhost:8080
- API 文档: http://localhost:8080/swagger/index.html

## 使用示例

### 1. 自然语言查询

```bash
curl -X POST http://localhost:8080/api/v1/iflow/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "为什么 CPU 使用率这么高？"
  }'
```

### 2. 智能分析

```bash
curl -X POST http://localhost:8080/api/v1/analysis/question \
  -H "Content-Type: application/json" \
  -d '{
    "question": "分析最近 1 小时的系统性能问题",
    "start_time": "1h",
    "end_time": "now"
  }'
```

### 3. 查询所有数据源

```bash
curl -X POST http://localhost:8080/api/v1/datasources/query-all \
  -H "Content-Type: application/json" \
  -d '{
    "datasource": "grafana-app",
    "query": "cpu_usage",
    "type": "metrics",
    "start_time": "1h",
    "end_time": "now"
  }'
```

## 项目结构

```
genyin/
├── backend/              # Go 后端
│   ├── cmd/             # 主程序入口
│   ├── internal/        # 内部包
│   │   ├── api/        # API 处理器
│   │   ├── service/    # 业务逻辑
│   │   │   ├── datasource.go      # 数据源管理
│   │   │   ├── analyzer.go        # 智能分析引擎
│   │   │   ├── iflow.go           # iFlow CLI 集成
│   │   │   └── grafana_service.go # Grafana API
│   │   └── pkg/        # 工具包
│   └── configs/        # 配置文件
├── frontend/           # React 前端
│   └── src/
│       ├── pages/      # 页面
│       └── services/   # API 服务
└── docker/             # Docker 配置
```

## API 端点

### 数据源 API
- `GET /api/v1/datasources/status` - 获取数据源状态
- `POST /api/v1/datasources/query` - 查询特定数据源
- `POST /api/v1/datasources/query-all` - 查询所有数据源

### 分析 API
- `POST /api/v1/analysis/question` - 分析问题

### iFlow CLI API
- `POST /api/v1/iflow/chat` - 聊天接口
- `POST /api/v1/iflow/chat/stream` - 流式聊天
- `GET /api/v1/iflow/history` - 获取聊天历史

## 贡献指南

欢迎贡献！请查看项目仓库了解详情。

## 许可证

MIT License