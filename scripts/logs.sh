#!/bin/bash

# View Genyin Platform logs

cd "$(dirname "$0")/../docker"

if [ -z "$1" ]; then
    echo "📋 Showing all logs (Ctrl+C to exit)..."
    docker-compose logs -f
else
    echo "📋 Showing logs for $1 (Ctrl+C to exit)..."
    docker-compose logs -f "$1"
fi