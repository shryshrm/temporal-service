package main

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func main() {
	c, err := client.Dial(client.Options{
		HostPort: "localhost:7233",
	})
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	w := worker.New(c, "SAMPLE_TASK_QUEUE", worker.Options{})

	// Register original workflow
	w.RegisterWorkflow(SampleWorkflow)
	w.RegisterActivity(SayHelloActivity)

	// Register new resilience demo workflow and activities
	w.RegisterWorkflow(LongRunningServiceWorkflow)
	w.RegisterActivity(ValidateOrderActivity)
	w.RegisterActivity(FinalizeOrderActivity)
	w.RegisterActivity(CheckInventoryActivity)
	w.RegisterActivity(ReserveItemsActivity)
	w.RegisterActivity(ProcessPaymentActivity)
	w.RegisterActivity(SendNotificationActivity)

	// Register compensation activities (Saga pattern)
	w.RegisterActivity(CancelValidationActivity)
	w.RegisterActivity(ReleaseInventoryActivity)
	w.RegisterActivity(CancelReservationActivity)
	w.RegisterActivity(RefundPaymentActivity)
	w.RegisterActivity(CancelOrderActivity)

	log.Println("🚀 Worker started on SAMPLE_TASK_QUEUE")
	log.Println("📋 Registered workflows: SampleWorkflow, LongRunningServiceWorkflow")
	log.Println("⚙️  Registered activities: All Service A and Service B activities")

	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatal(err)
	}
}
