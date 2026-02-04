#!/bin/bash

# Ensure we are in the project root
cd "$(dirname "$0")/.."

echo "🚀 Starting Phase 0: Basic Integration Test"

# Setup Virtual Environment if it doesn't exist
if [ ! -d ".venv" ]; then
    echo "📦 Creating Virtual Environment..."
    python3 -m venv .venv
fi

# Activate VENV and install requirements
echo "📥 Installing Python dependencies (skipping full for speed)..."
# source .venv/bin/activate
# pip install -r engine/requirements.txt > /dev/null 2>&1
.venv/bin/pip install pyzmq > /dev/null 2>&1

# Run the Python Brain in the background
echo "🧠 Starting Python Brain..."
.venv/bin/python engine/bridge/main.py &
PYTHON_PID=$!

# Wait a bit for the brain to start listening
sleep 2

# Run the Go Ingestor
echo "💪 Starting Go Ingestor..."
./chapa-server &
GO_PID=$!

# Let them run for a few seconds
sleep 10

# Cleanup
echo "🛑 Stopping processes..."
kill $PYTHON_PID $GO_PID
echo "✅ Test finished."