#!/bin/bash

# Quick Deploy Script - 本地运行（不使用 Docker）

set -e

echo "🚀 Starting Genyin Platform (Local Mode)..."

# 检查 Go 和 Node.js
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go first."
    exit 1
fi

if ! command -v npm &> /dev/null; then
    echo "❌ Node.js/npm is not installed. Please install Node.js first."
    exit 1
fi

# 启动后端
echo "📦 Starting backend..."
cd "$(dirname "$0")/../backend"
go mod download
nohup go run cmd/main.go > /tmp/genyin-backend.log 2>&1 &
BACKEND_PID=$!
echo "Backend started with PID: $BACKEND_PID"
echo $BACKEND_PID > /tmp/genyin-backend.pid

# 等待后端启动
echo "⏳ Waiting for backend to start..."
sleep 5

# 检查后端健康状态
if curl -f http://localhost:8080/health > /dev/null 2>&1; then
    echo "✅ Backend is healthy"
else
    echo "⚠️  Backend may not be ready yet"
fi

# 启动前端
echo "📦 Starting frontend..."
cd "$(dirname "$0")/../frontend"
npm install
nohup npm run dev > /tmp/genyin-frontend.log 2>&1 &
FRONTEND_PID=$!
echo "Frontend started with PID: $FRONTEND_PID"
echo $FRONTEND_PID > /tmp/genyin-frontend.pid

echo ""
echo "✅ Deployment completed successfully!"
echo ""
echo "🌐 Access the platform at:"
echo "   - 前端界面: http://localhost:3000"
echo "   - 后端 API: http://localhost:8080"
echo "   - 健康检查: http://localhost:8080/health"
echo "   - API 文档: http://localhost:8080/swagger/index.html"
echo ""
echo "👤 Login credentials:"
echo "   - Username: admin"
echo "   - Password: admin123"
echo ""
echo "📝 To view logs:"
echo "   Backend: tail -f /tmp/genyin-backend.log"
echo "   Frontend: tail -f /tmp/genyin-frontend.log"
echo ""
echo "🛑 To stop the platform:"
echo "   ./scripts/quick-stop.sh"
echo ""