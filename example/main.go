package main

import (
	"context"
	"log"
	"time"

	"github.com/traceaihq/traceai-go"
)

func main() {
	client := traceai.NewClient(traceai.Config{
		BaseURL:       "http://localhost:8080",
		APIKey:        "dev-token",
		HTTPTimeout:   5 * time.Second,
		BatchSize:     10,
		FlushInterval: time.Second,
		QueueSize:     100,
	})
	defer func() {
		if err := client.Close(context.Background()); err != nil {
			log.Printf("close client: %v", err)
		}
	}()

	ctx := context.Background()

	ctx, trace := traceai.StartTrace(ctx, client, traceai.StartTraceOptions{
		WorkflowName: "summarize_ticket",
		UserID:       "user_123",
		Metadata: map[string]interface{}{
			"env": "dev",
		},
	})

	trace.LogStep(traceai.StepOptions{
		StepName: "prepare_prompt",
		Input:    "Summarize the support ticket",
		Output:   "Prompt prepared",
		Success:  true,
	})

	result, err := trace.CaptureStep("llm_call", func() (string, error) {
		time.Sleep(100 * time.Millisecond)
		return "Customer cannot sign in from mobile devices.", nil
	}, traceai.StepOptions{
		Input:   "Summarize the support ticket",
		Model:   "gpt-4.1-mini",
		CostUSD: 0.002,
	})
	if err != nil {
		trace.End(false, err.Error())
		return
	}

	if traced, ok := traceai.FromContext(ctx); ok {
		traced.LogStep(traceai.StepOptions{
			StepName: "store_summary",
			Input:    result,
			Output:   "Summary persisted",
			Success:  true,
		})
	}

	trace.End(true, "")
}
