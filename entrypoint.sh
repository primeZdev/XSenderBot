#!/bin/bash
set -e

echo "Installing dependencies..."
cd /app
uv sync

echo "Running migrations..."
cd /app/core
uv run alembic upgrade head

echo "Starting server..."
cd /app
exec uv run python main.py

echo "Press Ctrl+C to exit log."