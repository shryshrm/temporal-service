package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.temporal.io/sdk/client"
)

func main() {
	c, err := client.Dial(client.Options{
		HostPort: "localhost:7233",
	})
	if err != nil {
		log.Fatal("❌ Failed to connect to Temporal:", err)
	}
	defer c.Close()

	// Generate unique order ID
	orderID := fmt.Sprintf("ORDER-%d", time.Now().Unix())

	options := client.StartWorkflowOptions{
		ID:        fmt.Sprintf("long-running-demo-%d", time.Now().Unix()),
		TaskQueue: "SAMPLE_TASK_QUEUE",
	}

	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("🎯 TEMPORAL RESILIENCE DEMO - Long Running Workflow")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()

	we, err := c.ExecuteWorkflow(
		context.Background(),
		options,
		"LongRunningServiceWorkflow",
		orderID,
	)
	if err != nil {
		log.Fatal("❌ Failed to start workflow:", err)
	}

	fmt.Println("✅ Workflow started successfully!")
	fmt.Println("📦 Order ID:", orderID)
	fmt.Println("🔑 Workflow ID:", we.GetID())
	fmt.Println("🔄 Run ID:", we.GetRunID())
	fmt.Println()
	fmt.Println("🌐 View in Temporal UI:")
	fmt.Printf("   http://localhost:8080/namespaces/default/workflows/%s/%s\n", we.GetID(), we.GetRunID())
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("🧪 DEMO INSTRUCTIONS - Try These Failure Scenarios:")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()
	fmt.Println("Scenario 1: Kill the Worker (Service goes down)")
	fmt.Println("  1. Find worker process: ps aux | grep 'worker/main.go'")
	fmt.Println("  2. Kill it: kill -9 <PID>")
	fmt.Println("  3. Wait 30 seconds (watch activities timeout)")
	fmt.Println("  4. Restart worker: go run ./worker/*.go")
	fmt.Println("  5. ✨ Workflow will resume from where it stopped!")
	fmt.Println()
	fmt.Println("Scenario 2: Stop Temporal Server (Total system failure)")
	fmt.Println("  1. Stop Temporal: docker-compose stop temporal")
	fmt.Println("  2. Wait 30 seconds")
	fmt.Println("  3. Restart Temporal: docker-compose start temporal")
	fmt.Println("  4. Wait for temporal to be healthy (30 seconds)")
	fmt.Println("  5. ✨ Workflow resumes from DB state!")
	fmt.Println()
	fmt.Println("Scenario 3: Random Activity Failures (Built-in)")
	fmt.Println("  - Activities have 10-25% random failure rate")
	fmt.Println("  - Watch the UI to see automatic retries")
	fmt.Println("  - ✨ Temporal retries until success!")
	fmt.Println()
	fmt.Println("Scenario 4: Payment Webhook (Signal)")
	fmt.Println("  - After Step 4, workflow PAUSES waiting for payment webhook")
	fmt.Println("  - Send a success webhook:")
	fmt.Printf("      go run ./send-webhook/ %s success\n", we.GetID())
	fmt.Println("  - Or send a failure webhook (triggers Saga rollback):")
	fmt.Printf("      go run ./send-webhook/ %s fail\n", we.GetID())
	fmt.Println("  - If no webhook arrives within 5 minutes, workflow times out and rolls back")
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("⏱️  Workflow Timeline (if no manual intervention):")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("  Step 1:  Validate Order         (3s)")
	fmt.Println("  [Wait 10s]")
	fmt.Println("  Step 2:  Check Inventory         (20s with heartbeats)")
	fmt.Println("  [Wait 15s]")
	fmt.Println("  Step 3:  Reserve Items           (16s with heartbeats)")
	fmt.Println("  [Wait 20s]")
	fmt.Println("  Step 4:  Initiate Payment        (18s with heartbeats)")
	fmt.Println("  Step 4b: ⏳ WAIT for webhook     (up to 5 min timeout)")
	fmt.Println("  [Wait 10s]")
	fmt.Println("  Step 5:  Finalize Order          (4s)")
	fmt.Println("  [Wait 5s]")
	fmt.Println("  Step 6:  Send Notification       (10s with heartbeats)")
	fmt.Println("  ────────────────────────────────────────")
	fmt.Println("  Total: ~2-3 min + webhook wait time")
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("📊 Monitoring:")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()
	fmt.Println("Watch workflow status in real-time:")
	fmt.Printf("  go run ./monitor/main.go %s\n", we.GetID())
	fmt.Println()
	fmt.Println("Or use the check status script:")
	fmt.Printf("  ./check-status.sh %s\n", we.GetID())
	fmt.Println()
	fmt.Println("Check worker logs:")
	fmt.Println("  (watch the terminal where worker is running)")
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()
	fmt.Println("🔥 The workflow is now running! Try killing services to see resilience in action.")
	fmt.Println()
}
