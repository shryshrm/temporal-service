package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"go.temporal.io/sdk/activity"
)

func SayHelloActivity(ctx context.Context, name string) (string, error) {
	return "Hello " + name, nil
}

// Service A Activities (more reliable)

func ValidateOrderActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("🔍 ValidateOrderActivity started", "orderID", orderID)

	// Simulate processing time
	time.Sleep(3 * time.Second)

	// 3% chance of failure to demonstrate retry
	if rand.Float32() < 0.03 {
		logger.Warn("⚠️ Validation temporarily failed, will retry...")
		return "", fmt.Errorf("validation service temporarily unavailable")
	}

	result := fmt.Sprintf("Order %s validated successfully", orderID)
	logger.Info("✅ ValidateOrderActivity completed", "result", result)
	return result, nil
}

func FinalizeOrderActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("🎯 FinalizeOrderActivity started", "orderID", orderID)

	// Simulate processing time
	time.Sleep(4 * time.Second)

	result := fmt.Sprintf("Order %s finalized and ready for fulfillment", orderID)
	logger.Info("✅ FinalizeOrderActivity completed", "result", result)
	return result, nil
}

// Service B Activities (prone to failures, demonstrates resilience)

func CheckInventoryActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("📦 CheckInventoryActivity started", "orderID", orderID)

	// Simulate long-running operation with heartbeats
	for i := 0; i < 10; i++ {
		time.Sleep(2 * time.Second)
		activity.RecordHeartbeat(ctx, fmt.Sprintf("Checking inventory... %d%%", (i+1)*10))

		// 5% chance of failure on each iteration
		if rand.Float32() < 0.05 {
			logger.Warn("⚠️ Inventory check failed, will retry...")
			return "", fmt.Errorf("inventory service connection lost")
		}
	}

	result := fmt.Sprintf("Inventory available for order %s", orderID)
	logger.Info("✅ CheckInventoryActivity completed", "result", result)
	return result, nil
}

func ReserveItemsActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("🔒 ReserveItemsActivity started", "orderID", orderID)

	// Simulate operation with heartbeats
	for i := 0; i < 8; i++ {
		time.Sleep(2 * time.Second)
		activity.RecordHeartbeat(ctx, fmt.Sprintf("Reserving items... %d%%", (i+1)*12))

		// 5% chance of failure
		if rand.Float32() < 0.05 {
			logger.Warn("⚠️ Reservation failed, will retry...")
			return "", fmt.Errorf("reservation service error")
		}
	}

	result := fmt.Sprintf("Items reserved for order %s", orderID)
	logger.Info("✅ ReserveItemsActivity completed", "result", result)
	return result, nil
}

func ProcessPaymentActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("💳 ProcessPaymentActivity started", "orderID", orderID)

	// Simulate payment processing with heartbeats
	for i := 0; i < 6; i++ {
		time.Sleep(3 * time.Second)
		activity.RecordHeartbeat(ctx, fmt.Sprintf("Processing payment... %d%%", (i+1)*16))

		// 8% chance of failure (payment gateway issues)
		if rand.Float32() < 0.08 {
			logger.Warn("⚠️ Payment processing failed, will retry...")
			return "", fmt.Errorf("payment gateway timeout")
		}
	}

	result := fmt.Sprintf("Payment processed for order %s", orderID)
	logger.Info("✅ ProcessPaymentActivity completed", "result", result)
	return result, nil
}

func SendNotificationActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("📧 SendNotificationActivity started", "orderID", orderID)

	// Simulate notification with heartbeats
	for i := 0; i < 5; i++ {
		time.Sleep(2 * time.Second)
		activity.RecordHeartbeat(ctx, fmt.Sprintf("Sending notification... %d%%", (i+1)*20))

		// 3% chance of failure
		if rand.Float32() < 0.03 {
			logger.Warn("⚠️ Notification failed, will retry...")
			return "", fmt.Errorf("notification service unavailable")
		}
	}

	result := fmt.Sprintf("Notification sent for order %s", orderID)
	logger.Info("✅ SendNotificationActivity completed", "result", result)
	return result, nil
}

// ============ Compensation Activities (Saga Pattern) ============

func CancelValidationActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("⏪ CancelValidationActivity - Rolling back validation", "orderID", orderID)
	time.Sleep(1 * time.Second)
	result := fmt.Sprintf("Validation cancelled for order %s", orderID)
	logger.Info("✅ Validation rolled back", "result", result)
	return result, nil
}

func ReleaseInventoryActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("⏪ ReleaseInventoryActivity - Releasing reserved inventory", "orderID", orderID)
	time.Sleep(2 * time.Second)
	result := fmt.Sprintf("Inventory released for order %s", orderID)
	logger.Info("✅ Inventory released", "result", result)
	return result, nil
}

func CancelReservationActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("⏪ CancelReservationActivity - Cancelling item reservation", "orderID", orderID)
	time.Sleep(2 * time.Second)
	result := fmt.Sprintf("Reservation cancelled for order %s", orderID)
	logger.Info("✅ Reservation cancelled", "result", result)
	return result, nil
}

func RefundPaymentActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("⏪ RefundPaymentActivity - Refunding payment", "orderID", orderID)
	time.Sleep(3 * time.Second)
	result := fmt.Sprintf("Payment refunded for order %s", orderID)
	logger.Info("✅ Payment refunded", "result", result)
	return result, nil
}

func CancelOrderActivity(ctx context.Context, orderID string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("⏪ CancelOrderActivity - Cancelling finalized order", "orderID", orderID)
	time.Sleep(2 * time.Second)
	result := fmt.Sprintf("Order %s cancelled", orderID)
	logger.Info("✅ Order cancelled", "result", result)
	return result, nil
}
