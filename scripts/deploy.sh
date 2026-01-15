#!/bin/bash

# Genyin Platform Deployment Script

set -e

echo "🚀 Starting Genyin Platform deployment..."

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    exit 1
fi

# Check if Docker Compose is installed
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

# Navigate to the docker directory
cd "$(dirname "$0")/../docker"

# Build and start services
echo "📦 Building and starting services..."
docker-compose up -d --build

# Wait for services to be ready
echo "⏳ Waiting for services to be ready..."
sleep 15

# Check service status
echo "📊 Checking service status..."
docker-compose ps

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
echo "   docker-compose logs -f"
echo ""
echo "🛑 To stop the platform:"
echo "   docker-compose down"
echo ""