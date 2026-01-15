#!/bin/bash

# Stop Genyin Platform

set -e

echo "🛑 Stopping Genyin Platform..."

cd "$(dirname "$0")/../docker"

docker-compose down

echo "✅ Platform stopped successfully!"