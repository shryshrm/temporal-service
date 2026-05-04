package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"go.temporal.io/sdk/client"
)

// PaymentWebhookSignal matches the struct in the workflow
type PaymentWebhookSignal struct {
	TransactionID string  `json:"transaction_id"`
	Status        string  `json:"status"` // "SUCCESS" or "FAILED"
	Reason        string  `json:"reason"`
	Amount        float64 `json:"amount"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ./send-webhook/ <workflow-id> [success|fail]")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  go run ./send-webhook/ long-running-demo-123456789          # sends SUCCESS webhook")
		fmt.Println("  go run ./send-webhook/ long-running-demo-123456789 success  # sends SUCCESS webhook")
		fmt.Println("  go run ./send-webhook/ long-running-demo-123456789 fail     # sends FAILED webhook")
		os.Exit(1)
	}

	workflowID := os.Args[1]
	status := "SUCCESS"
	reason := ""

	if len(os.Args) >= 3 && os.Args[2] == "fail" {
		status = "FAILED"
		reason = "Card declined by issuing bank"
	}

	c, err := client.Dial(client.Options{
		HostPort: "localhost:7233",
	})
	if err != nil {
		log.Fatal("❌ Failed to connect to Temporal:", err)
	}
	defer c.Close()

	signal := PaymentWebhookSignal{
		TransactionID: "TXN-" + workflowID,
		Status:        status,
		Reason:        reason,
		Amount:        99.99,
	}

	fmt.Println("═══════════════════════════════════════════════════")
	fmt.Println("📨 Sending Payment Webhook Signal")
	fmt.Println("═══════════════════════════════════════════════════")
	fmt.Println("  Workflow ID:", workflowID)
	fmt.Println("  Status:", status)
	if reason != "" {
		fmt.Println("  Reason:", reason)
	}
	fmt.Println("  Transaction ID:", signal.TransactionID)
	fmt.Println()

	err = c.SignalWorkflow(
		context.Background(),
		workflowID,
		"", // empty run ID = latest run
		"payment-webhook",
		signal,
	)
	if err != nil {
		log.Fatal("❌ Failed to send signal:", err)
	}

	fmt.Println("✅ Payment webhook signal sent successfully!")
	fmt.Println()
	if status == "SUCCESS" {
		fmt.Println("🎉 The workflow will now continue to the next step.")
	} else {
		fmt.Println("⚠️  The workflow will run Saga compensations (rollback).")
	}
}

