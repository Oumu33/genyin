#!/bin/bash

# Genyin Platform Build Script

set -e

echo "🏗️  Building Genyin Platform Docker images..."

# Build backend image
echo "📦 Building backend image..."
cd "$(dirname "$0")/.."
docker build -t genyin-backend:latest -f backend/Dockerfile ./backend

# Build frontend image
echo "📦 Building frontend image..."
docker build -t genyin-frontend:latest -f frontend/Dockerfile ./frontend

echo "✅ Build completed successfully!"
echo ""
echo "📝 Images built:"
echo "   - genyin-backend:latest"
echo "   - genyin-frontend:latest"
echo ""
echo "🚀 To start the platform, run:"
echo "   ./scripts/deploy.sh"
echo ""