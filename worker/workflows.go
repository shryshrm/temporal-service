package main

import (
	"fmt"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func SampleWorkflow(ctx workflow.Context, name string) (string, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var result string
	err := workflow.ExecuteActivity(ctx, SayHelloActivity, name).Get(ctx, &result)
	if err != nil {
		return "", err
	}

	return result, nil
}

// compensationFunc represents a compensation action to undo a completed step
type compensationFunc struct {
	name     string
	activity interface{}
	orderID  string
}

// PaymentWebhookSignal represents the payload received from a payment gateway webhook
type PaymentWebhookSignal struct {
	TransactionID string  `json:"transaction_id"`
	Status        string  `json:"status"` // "SUCCESS" or "FAILED"
	Reason        string  `json:"reason"` // Reason for failure (if any)
	Amount        float64 `json:"amount"`
}

// runCompensations executes all compensation activities in reverse order
func runCompensations(ctx workflow.Context, compensations []compensationFunc) {
	logger := workflow.GetLogger(ctx)
	logger.Info("🔄 Running compensations (Saga rollback)...", "steps", len(compensations))

	compensationCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    1 * time.Second,
			BackoffCoefficient: 1.5,
			MaximumInterval:    10 * time.Second,
			MaximumAttempts:    10,
		},
	})

	for i := len(compensations) - 1; i >= 0; i-- {
		comp := compensations[i]
		logger.Info("⏪ Compensating", "step", comp.name)
		var result string
		err := workflow.ExecuteActivity(compensationCtx, comp.activity, comp.orderID).Get(compensationCtx, &result)
		if err != nil {
			logger.Error("❌ Compensation failed", "step", comp.name, "error", err)
		} else {
			logger.Info("✅ Compensation succeeded", "step", comp.name, "result", result)
		}
	}
	logger.Info("🔄 All compensations executed")
}

// waitForPaymentWebhook waits for an external payment confirmation signal with a timeout
func waitForPaymentWebhook(ctx workflow.Context, timeout time.Duration) (PaymentWebhookSignal, bool) {
	var payload PaymentWebhookSignal
	ch := workflow.GetSignalChannel(ctx, "payment-webhook")

	timeoutCtx, cancelTimeout := workflow.WithCancel(ctx)
	timer := workflow.NewTimer(timeoutCtx, timeout)

	selector := workflow.NewSelector(ctx)
	received := false

	selector.AddReceive(ch, func(c workflow.ReceiveChannel, _ bool) {
		c.Receive(ctx, &payload)
		received = true
		cancelTimeout()
	})
	selector.AddFuture(timer, func(_ workflow.Future) {
		received = false
	})
	selector.Select(ctx)

	return payload, received
}

// LongRunningServiceWorkflow demonstrates resilience with service failures and Saga compensation
func LongRunningServiceWorkflow(ctx workflow.Context, orderID string) (string, error) {
	logger := workflow.GetLogger(ctx)
	logger.Info("🚀 Starting long-running workflow", "orderID", orderID)

	var compensations []compensationFunc

	serviceACtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    1 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    10 * time.Second,
			MaximumAttempts:    3,
		},
	})

	serviceBCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Minute,
		HeartbeatTimeout:    10 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    2 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    30 * time.Second,
			MaximumAttempts:    5,
		},
	})

	// --- Step 1: Validate Order (Service A) ---
	logger.Info("📝 Step 1: Validating order...")
	var validationResult string
	if err := workflow.ExecuteActivity(serviceACtx, ValidateOrderActivity, orderID).Get(serviceACtx, &validationResult); err != nil {
		return "", fmt.Errorf("order validation failed: %w", err)
	}
	logger.Info("✅ Order validated")
	compensations = append(compensations, compensationFunc{"CancelValidation", CancelValidationActivity, orderID})

	_ = workflow.Sleep(ctx, 10*time.Second)

	// --- Step 2: Check Inventory (Service B, read-only) ---
	logger.Info("📦 Step 2: Checking inventory...")
	var inventoryResult string
	if err := workflow.ExecuteActivity(serviceBCtx, CheckInventoryActivity, orderID).Get(serviceBCtx, &inventoryResult); err != nil {
		runCompensations(ctx, compensations)
		return "", fmt.Errorf("inventory check failed, saga rolled back: %w", err)
	}
	logger.Info("✅ Inventory available")
	// No compensation needed — read-only operation

	_ = workflow.Sleep(ctx, 15*time.Second)

	// --- Step 3: Reserve Items (Service B) ---
	logger.Info("🔒 Step 3: Reserving items...")
	var reservationResult string
	if err := workflow.ExecuteActivity(serviceBCtx, ReserveItemsActivity, orderID).Get(serviceBCtx, &reservationResult); err != nil {
		runCompensations(ctx, compensations)
		return "", fmt.Errorf("item reservation failed, saga rolled back: %w", err)
	}
	logger.Info("✅ Items reserved")
	compensations = append(compensations, compensationFunc{"CancelReservation", CancelReservationActivity, orderID})

	_ = workflow.Sleep(ctx, 20*time.Second)

	// --- Step 4: Initiate Payment (Service B) ---
	logger.Info("💳 Step 4: Initiating payment...")
	var paymentResult string
	if err := workflow.ExecuteActivity(serviceBCtx, ProcessPaymentActivity, orderID).Get(serviceBCtx, &paymentResult); err != nil {
		runCompensations(ctx, compensations)
		return "", fmt.Errorf("payment initiation failed, saga rolled back: %w", err)
	}
	logger.Info("✅ Payment initiated, waiting for webhook...")

	// --- Step 4b: Wait for Payment Webhook (Signal) ---
	logger.Info("⏳ Step 4b: Waiting for payment webhook...")
	webhook, received := waitForPaymentWebhook(ctx, 5*time.Minute)
	if !received {
		runCompensations(ctx, compensations)
		return "", fmt.Errorf("payment webhook timed out, saga rolled back")
	}
	if webhook.Status != "SUCCESS" {
		runCompensations(ctx, compensations)
		return "", fmt.Errorf("payment failed via webhook: %s", webhook.Reason)
	}
	logger.Info("✅ Payment confirmed", "transactionID", webhook.TransactionID)
	compensations = append(compensations, compensationFunc{"RefundPayment", RefundPaymentActivity, orderID})

	_ = workflow.Sleep(ctx, 10*time.Second)

	// --- Step 5: Finalize Order (Service A) ---
	logger.Info("🎉 Step 5: Finalizing order...")
	var finalResult string
	if err := workflow.ExecuteActivity(serviceACtx, FinalizeOrderActivity, orderID).Get(serviceACtx, &finalResult); err != nil {
		runCompensations(ctx, compensations)
		return "", fmt.Errorf("order finalization failed, saga rolled back: %w", err)
	}
	logger.Info("✅ Order finalized")
	compensations = append(compensations, compensationFunc{"CancelOrder", CancelOrderActivity, orderID})

	_ = workflow.Sleep(ctx, 5*time.Second)

	// --- Step 6: Send Notification (Service B, non-critical) ---
	logger.Info("📧 Step 6: Sending notification...")
	var notificationResult string
	if err := workflow.ExecuteActivity(serviceBCtx, SendNotificationActivity, orderID).Get(serviceBCtx, &notificationResult); err != nil {
		logger.Warn("⚠️ Notification failed but order is complete, skipping", "error", err)
	}

	summary := fmt.Sprintf("Order %s completed: validated → inventory → reserved → paid → finalized → notified", orderID)
	logger.Info("🎊 Workflow completed!", "summary", summary)
	return summary, nil
}
