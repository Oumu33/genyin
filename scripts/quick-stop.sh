#!/bin/bash

# Stop Local Deployment

set -e

echo "🛑 Stopping Genyin Platform..."

# 停止后端
if [ -f /tmp/genyin-backend.pid ]; then
    BACKEND_PID=$(cat /tmp/genyin-backend.pid)
    if ps -p $BACKEND_PID > /dev/null; then
        kill $BACKEND_PID
        echo "✅ Backend stopped (PID: $BACKEND_PID)"
    fi
    rm /tmp/genyin-backend.pid
fi

# 停止前端
if [ -f /tmp/genyin-frontend.pid ]; then
    FRONTEND_PID=$(cat /tmp/genyin-frontend.pid)
    if ps -p $FRONTEND_PID > /dev/null; then
        kill $FRONTEND_PID
        echo "✅ Frontend stopped (PID: $FRONTEND_PID)"
    fi
    rm /tmp/genyin-frontend.pid
fi

# 清理其他进程
pkill -f "go run cmd/main.go" 2>/dev/null || true
pkill -f "npm run dev" 2>/dev/null || true

echo "✅ Platform stopped successfully!"