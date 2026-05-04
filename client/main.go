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
		log.Fatal(err)
	}
	defer c.Close()

	// Generate unique workflow ID with timestamp
	workflowID := fmt.Sprintf("sample-workflow-%d", time.Now().Unix())

	options := client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: "SAMPLE_TASK_QUEUE",
	}

	we, err := c.ExecuteWorkflow(
		context.Background(),
		options,
		"SampleWorkflow",
		"Temporal",
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("✅ Started workflow:", we.GetID(), we.GetRunID())
	log.Println("🌐 View in UI: http://localhost:8080/namespaces/default/workflows/" + we.GetID() + "/" + we.GetRunID())
}
