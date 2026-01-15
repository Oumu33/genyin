# Genyin Platform - 快速开始指南

## 前置要求

确保你的系统已安装以下软件：

- Docker 20.10+
- Docker Compose 2.0+
- (可选) Go 1.21+ (用于本地开发)
- (可选) Node.js 18+ (用于本地开发)

## 一键部署

### 1. 克隆项目

```bash
git clone https://github.com/your-org/genyin.git
cd genyin
```

### 2. 启动平台

```bash
./scripts/deploy.sh
```

或者手动启动：

```bash
cd docker
docker-compose up -d
```

### 3. 访问平台

部署完成后，你可以通过以下 URL 访问各个服务：

- **前端界面**: http://localhost:3000
- **后端 API**: http://localhost:8080
- **Grafana**: http://localhost:3001 (用户名: admin, 密码: admin)
- **API 文档**: http://localhost:8080/swagger/index.html
- **VictoriaMetrics**: http://localhost:8428
- **Loki**: http://localhost:3100

## 本地开发

### 后端开发

```bash
cd backend
go mod download
go run cmd/main.go
```

后端服务将在 http://localhost:8080 启动。

### 前端开发

```bash
cd frontend
npm install
npm run dev
```

前端服务将在 http://localhost:3000 启动。

## 常用命令

### 查看服务状态

```bash
cd docker
docker-compose ps
```

### 查看日志

```bash
# 查看所有服务日志
./scripts/logs.sh

# 查看特定服务日志
./scripts/logs.sh backend
./scripts/logs.sh frontend
```

### 停止服务

```bash
./scripts/stop.sh
```

或

```bash
cd docker
docker-compose down
```

### 重启服务

```bash
cd docker
docker-compose restart
```

### 重启特定服务

```bash
cd docker
docker-compose restart backend
```

## 配置说明

### 后端配置

后端配置文件位于 `backend/configs/config.yaml`：

```yaml
server:
  port: 8080
  mode: debug

database:
  victoria_metrics:
    url: http://localhost:8428
  loki:
    url: http://localhost:3100

grafana:
  url: http://localhost:3001
```

### 前端配置

前端配置位于 `frontend/vite.config.ts`：

```typescript
export default defineConfig({
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
```

## 核心功能

### 1. 仪表盘

- 系统概览
- 设备统计
- 告警概览
- 资源使用率

### 2. 指标查询

- PromQL 查询
- 时间范围选择
- 图表可视化
- 异常分析

### 3. 日志查询

- LogQL 查询
- 日志过滤
- 实时搜索
- 日志详情

### 4. 网络拓扑

- 自动发现
- 拓扑可视化
- 设备详情
- 连接关系

### 5. 告警管理

- 告警列表
- 告警创建
- 告警处理
- 告警通知

### 6. 故障排查

- 智能分析
- 根因定位
- 自动修复
- 修复建议

## 故障排查

### 服务无法启动

检查端口是否被占用：

```bash
# 检查端口占用
netstat -tlnp | grep -E '3000|8080|3001|8428|3100'
```

### 查看服务日志

```bash
cd docker
docker-compose logs -f [service-name]
```

### 重置数据

```bash
cd docker
docker-compose down -v
docker-compose up -d
```

## 技术栈

### 后端

- Go 1.21+
- Gin Web Framework
- Zap 日志库
- Viper 配置管理

### 前端

- React 18
- TypeScript
- Vite
- Ant Design
- ECharts
- React Force Graph

### 可观测性组件

- VictoriaMetrics (时序数据库)
- Loki (日志聚合)
- Grafana (可视化)
- Mimir (分布式指标存储)
- Tempo (分布式追踪)
- Pyroscope (性能分析)

## 下一步

- 查看 [README.md](README.md) 了解项目详情
- 查看 [API 文档](http://localhost:8080/swagger/index.html) 了解 API 接口
- 查看 [Grafana](http://localhost:3001) 创建自定义仪表盘

## 贡献

欢迎贡献！请查看项目仓库了解详情。

## 许可证

MIT License

## 联系方式

- Issues: https://github.com/your-org/genyin/issues
- Email: support@genyin.io