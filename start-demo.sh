#!/bin/bash

# Temporal Resilience Demo - Complete Setup and Run Script

set -e

echo "═══════════════════════════════════════════════════════════════"
echo "🎯 TEMPORAL RESILIENCE DEMO - Complete Setup"
echo "═══════════════════════════════════════════════════════════════"
echo ""

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running!"
    echo ""
    echo "Please start Docker Desktop and wait for it to fully start."
    echo "Then run this script again."
    exit 1
fi

echo "✅ Docker is running"
echo ""

# Navigate to project directory
cd "/Users/chalomobility/IdeaProjects/Temporal Service"

# Check if any services are already running
if docker-compose ps | grep -q "Up"; then
    echo "⚠️  Some services are already running. Stopping them first..."
    docker-compose down
    echo ""
fi

# Start services
echo "🚀 Starting Temporal services..."
echo "   - PostgreSQL database"
echo "   - Temporal server"
echo "   - Temporal UI"
echo ""

docker-compose up -d

echo ""
echo "⏳ Waiting for services to become healthy..."
echo "   This takes about 30-60 seconds..."
echo ""

# Wait for postgres to be healthy
echo -n "   Waiting for PostgreSQL..."
for i in {1..30}; do
    if docker-compose ps postgres | grep -q "healthy"; then
        echo " ✅"
        break
    fi
    sleep 2
    echo -n "."
done

# Wait for temporal to be healthy
echo -n "   Waiting for Temporal Server..."
for i in {1..60}; do
    if docker-compose ps temporal | grep -q "healthy"; then
        echo " ✅"
        break
    fi
    sleep 2
    echo -n "."
done

# Wait a bit more for temporal-ui
echo -n "   Waiting for Temporal UI..."
sleep 5
echo " ✅"

echo ""
echo "═══════════════════════════════════════════════════════════════"
echo "✅ All services are running!"
echo "═══════════════════════════════════════════════════════════════"
echo ""

# Show status
docker-compose ps

echo ""
echo "═══════════════════════════════════════════════════════════════"
echo "🌐 Access Points:"
echo "═══════════════════════════════════════════════════════════════"
echo ""
echo "  Temporal UI:    http://localhost:8080"
echo "  Temporal gRPC:  localhost:7233"
echo ""

echo "═══════════════════════════════════════════════════════════════"
echo "🎬 Next Steps:"
echo "═══════════════════════════════════════════════════════════════"
echo ""
echo "1. Open Terminal 1 and start the worker:"
echo "   cd \"/Users/chalomobility/IdeaProjects/Temporal Service\""
echo "   go run ./worker/*.go"
echo ""
echo "2. Open Terminal 2 and start the demo:"
echo "   cd \"/Users/chalomobility/IdeaProjects/Temporal Service\""
echo "   go run ./demo-client/main.go"
echo ""
echo "3. Open your browser to:"
echo "   http://localhost:8080"
echo ""
echo "4. When workflow reaches Step 4b (waiting for payment webhook),"
echo "   open Terminal 3 and send the webhook signal:"
echo ""
echo "   ⚠️  Replace <workflow-id> with the Workflow ID printed by demo-client"
echo ""
echo "   # Approve payment:"
echo "   go run ./send-webhook/ <workflow-id> success"
echo ""
echo "   # Or decline payment (triggers Saga rollback):"
echo "   go run ./send-webhook/ <workflow-id> fail"
echo ""
echo "5. Follow the instructions in DEMO.md for failure scenarios!"
echo ""
echo "═══════════════════════════════════════════════════════════════"
echo ""

