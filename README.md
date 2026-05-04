# 🎯 Temporal Resilience Demo

A comprehensive demonstration of Temporal's ability to handle failures in long-running, distributed workflows.

## 🎬 Quick Start

```bash
# 1. Start all services (Docker, Temporal, PostgreSQL, UI)
./start-demo.sh

# 2. In Terminal 1 - Start the worker
go run ./worker/*.go

# 3. In Terminal 2 - Start the demo workflow
go run ./demo-client/main.go

# 4. Open browser to Temporal UI
open http://localhost:8080
```

Then follow the on-screen instructions to simulate failures!

---

## 📚 What's Included

### Core Components

- **`worker/`** - Workflow and activity implementations
  - `workflows.go` - Long-running workflow with 6 steps
  - `activities.go` - Service A and Service B activities with built-in failures
  - `main.go` - Worker process that executes workflows/activities

- **`client/`** - Original simple client (for reference)
  - `main.go` - Basic workflow starter

- **`demo-client/`** - Demo client with instructions
  - `main.go` - Starts demo workflow and prints instructions

- **`monitor/`** - Real-time workflow monitor
  - `main.go` - Polls and displays workflow status

### Scripts

- **`start-demo.sh`** - One-command setup (starts Docker, Temporal, waits for healthy)
- **`check-status.sh`** - Quick status check of services and workflow

### Documentation

- **`DEMO.md`** - Complete step-by-step demo guide with all failure scenarios
- **`SETUP.md`** - Original setup guide
- **`README.md`** - This file

### Configuration

- **`docker-compose.yml`** - Temporal stack (PostgreSQL, Temporal server, UI)
- **`go.mod`** - Go dependencies

---

## 🎯 What This Demonstrates

### 1. **Worker Crashes** 
Kill the worker process mid-execution → restart it → workflow continues from where it left off

### 2. **Temporal Server Crashes**
Stop the Temporal container → restart it → workflow resumes from PostgreSQL state

### 3. **Activity Failures**
Activities fail randomly (15-25% rate) → automatic retries with exponential backoff

### 4. **Long-Running Operations**
Workflow runs for 2-3 minutes with heartbeats, sleeps, and multiple service calls

### 5. **Durable Execution**
All state persists in PostgreSQL → nothing lost → exactly-once execution guaranteed

---

## 🏗️ Architecture

```
┌──────────────┐         ┌────────────────┐         ┌─────────────┐
│ demo-client  │────────▶│ Temporal       │◀───────│   worker    │
│  (Go app)    │  gRPC   │ (Frontend:7233)│  Poll  │  (Go app)   │
└──────────────┘         └────────────────┘         └─────────────┘
                                 │                          │
                                 │                          │
                                 ▼                          ▼
                         ┌────────────────┐        ┌──────────────┐
                         │   PostgreSQL   │        │  Activities  │
                         │  (Durable DB)  │        │  Execute     │
                         └────────────────┘        └──────────────┘
                                 ▲
                                 │
                         ┌────────────────┐
                         │  Temporal UI   │
                         │  (Port 8080)   │
                         └────────────────┘
```

---

## 🧪 Demo Workflow Steps

The `LongRunningServiceWorkflow` simulates an order processing system:

```
1. ValidateOrder (Service A)      - 3s processing
   [Wait 10s]
   
2. CheckInventory (Service B)     - 20s with heartbeats, can fail
   [Wait 15s]
   
3. ReserveItems (Service B)       - 16s with heartbeats, can fail
   [Wait 20s]
   
4. ProcessPayment (Service B)     - 18s with heartbeats, can fail
   [Wait 10s]
   
5. FinalizeOrder (Service A)      - 4s processing
   [Wait 5s]
   
6. SendNotification (Service B)   - 10s with heartbeats, can fail

Total Duration: ~2-3 minutes (without manual interventions)
```

**Built-in Failure Rates:**
- Service A activities: 10% random failure
- Service B activities: 15-25% random failure

All failures trigger automatic retries with exponential backoff!

---

## 🚀 Running the Demo

### Option 1: Automated Start (Recommended)

```bash
# Start everything
./start-demo.sh

# Follow the printed instructions
```

### Option 2: Manual Start

```bash
# 1. Start Docker services
docker-compose up -d

# 2. Wait for healthy (check with)
docker-compose ps

# 3. Start worker (Terminal 1)
go run ./worker/*.go

# 4. Start demo (Terminal 2)
go run ./demo-client/main.go

# 5. Monitor (Terminal 3, optional)
go run ./monitor/main.go <workflow-id>
```

---

## 🔥 Failure Scenarios to Try

### Scenario 1: Kill the Worker

```bash
# Find worker process
ps aux | grep 'worker/main.go'

# Kill it
kill -9 <PID>

# Wait 30 seconds, then restart
go run ./worker/*.go

# ✨ Workflow resumes automatically!
```

### Scenario 2: Stop Temporal Server

```bash
# Stop Temporal
docker-compose stop temporal

# Wait 30 seconds

# Restart
docker-compose start temporal

# Wait for healthy (30-60s)
docker-compose ps

# ✨ Workflow resumes from database!
```

### Scenario 3: Total Chaos

```bash
# Kill everything
kill -9 <worker-PID>
docker-compose stop temporal

# Wait 5 minutes ☕

# Restart everything
docker-compose start temporal
go run ./worker/*.go

# ✨ Workflow continues like nothing happened!
```

---

## 📊 Monitoring

### Option 1: Real-time Monitor

```bash
go run ./monitor/main.go <workflow-id>
```

Prints status updates every 5 seconds.

### Option 2: Status Check Script

```bash
./check-status.sh <workflow-id>
```

Shows current state of services and provides UI link.

### Option 3: Temporal UI (Best!)

Open http://localhost:8080

- See real-time workflow execution
- View activity timeline
- Check retry attempts
- Inspect event history

---

## 🐛 Troubleshooting

### Docker Not Running

```bash
# Check
docker ps

# If error, start Docker Desktop
# Wait 1-2 minutes for full startup
```

### Port 5432 Already in Use

Someone else is running PostgreSQL. Options:

1. **Stop the other PostgreSQL:**
   ```bash
   # Find what's using port 5432
   lsof -i :5432
   
   # Stop it (if safe)
   brew services stop postgresql
   # or
   sudo systemctl stop postgresql
   ```

2. **Don't expose the port** (already done in docker-compose.yml)
   - PostgreSQL only accessible within Docker network
   - No external port mapping needed

### Services Not Healthy

```bash
# Check logs
docker-compose logs temporal
docker-compose logs postgres

# Restart
docker-compose restart
```

### Worker Can't Connect

```bash
# Ensure Temporal is healthy
docker-compose ps

# Check Temporal logs
docker-compose logs temporal | tail -50

# Should see: "All services are started"
```

---

## 🧹 Cleanup

```bash
# Stop services (keeps data)
docker-compose stop

# Stop and remove containers (keeps data)
docker-compose down

# Remove everything including database
docker-compose down -v
```

---

## 📁 Project Structure

```
Temporal Service/
├── worker/
│   ├── main.go           # Worker process
│   ├── workflows.go      # Workflow definitions
│   └── activities.go     # Activity implementations
├── client/
│   └── main.go           # Simple client
├── demo-client/
│   └── main.go           # Demo client with instructions
├── monitor/
│   └── main.go           # Real-time monitor
├── docker-compose.yml    # Temporal stack
├── start-demo.sh         # One-command setup
├── check-status.sh       # Status checker
├── DEMO.md              # Detailed demo guide
├── SETUP.md             # Setup instructions
├── README.md            # This file
├── go.mod               # Go dependencies
└── go.sum               # Go dependency checksums
```

---

## 🎓 Key Learnings

After running this demo, you'll understand:

✅ **Durable Execution** - State persists through crashes  
✅ **Automatic Retries** - No custom retry logic needed  
✅ **Heartbeats** - Long-running activities report progress  
✅ **Workflow Sleep** - Durable timers that survive crashes  
✅ **Exactly-Once Execution** - No duplicate work, ever  
✅ **Crash Recovery** - Workers and server can crash freely  
✅ **Time Travel Debugging** - Complete event history  

---

## 🔗 Resources

- **Temporal Docs:** https://docs.temporal.io
- **Go SDK Docs:** https://pkg.go.dev/go.temporal.io/sdk
- **Temporal GitHub:** https://github.com/temporalio/temporal

---

## 🎉 Next Steps

1. **Run the demo** - See resilience in action
2. **Read DEMO.md** - Detailed scenario walkthroughs
3. **Modify the workflow** - Add your own steps
4. **Experiment** - Try different failure scenarios
5. **Build real workflows** - Apply to your use cases

---

## 💡 Pro Tips

1. **Keep the UI open** - Best way to see what's happening
2. **Check event history** - Shows every single thing that occurred
3. **Try multiple runs** - Different random failures each time
4. **Read the logs** - Emojis make it easy to follow
5. **Break things!** - That's the point of this demo

---

## ⚠️ Important Notes

- This is a **development setup** - Not production-ready
- Uses `auto-setup` image - All services in one container
- No authentication configured
- No TLS/SSL
- Single database instance

For production, you'd want:
- Separate service containers
- Multiple replicas
- Authentication & authorization
- TLS encryption
- High-availability database
- Proper monitoring & alerting

---

**Built with ❤️ to demonstrate Temporal's resilience**

Happy demonstrating! 🚀

