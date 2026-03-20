package main

import (
	"context"
	"fmt"
	"time"

	"github.com/traceaihq/traceai-go"
)

func main() {
	client := traceai.NewClient(traceai.Config{
		BaseURL:       "http://localhost:8080",
		APIKey:        "dev-key",
		BatchSize:     10,
		FlushInterval: 1 * time.Second,
	})
	defer client.Close(context.Background())

	ctx := context.Background()

	ctx, trace := traceai.StartTrace(ctx, client, traceai.StartTraceOptions{
		WorkflowName: "summarize_support_ticket",
		UserID:       "user_123",
		Metadata: map[string]string{
			"env": "dev",
		},
	})

	start := time.Now()
	prompt := "Summarize this support ticket in 3 bullet points."
	output := "• Login issue\n• Affected mobile only\n• Resolved by password reset"

	time.Sleep(120 * time.Millisecond)

	trace.LogStep(traceai.StepOptions{
		StepName: "llm_summary",
		Input:    prompt,
		Output:   output,
		Model:    "gpt-4.1-mini",
		Latency:  time.Since(start),
		CostUSD:  0.0018,
		Success:  true,
		Metadata: map[string]string{
			"provider": "openai",
		},
	})

	toolStart := time.Now()
	time.Sleep(40 * time.Millisecond)
	trace.LogStep(traceai.StepOptions{
		StepName: "ticket_lookup",
		ToolName: "postgres_search",
		Input:    "ticket_id=abc123",
		Output:   `{"status":"resolved"}`,
		Latency:  time.Since(toolStart),
		CostUSD:  0,
		Success:  true,
	})

	trace.End(true, "")

	fmt.Printf("trace sent: %s\n", trace.ID())
	_ = ctx
}
