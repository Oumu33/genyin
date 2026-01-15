#!/bin/bash

# Clean Genyin Platform

set -e

echo "🧹 Cleaning Genyin Platform..."

cd "$(dirname "$0")/../docker"

# Stop and remove containers
docker-compose down

# Remove images
echo "🗑️  Removing images..."
docker rmi genyin-backend:latest genyin-frontend:latest 2>/dev/null || true

# Remove volumes
echo "🗑️  Removing volumes..."
docker-compose down -v 2>/dev/null || true

echo "✅ Cleanup completed successfully!"