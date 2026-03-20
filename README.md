# TraceAI

Debug your AI workflows like code.

TraceAI helps you understand why your AI outputs succeed or fail by giving you step-level visibility into every workflow.

TraceAI is a lightweight Go SDK for tracing and debugging AI workflows.

It lets you start traces, log step-level events, and send them asynchronously to a backend ingest endpoint.

Think: logs + traces for AI workflows.

## Features

- Trace entire AI workflows
- Step-level logging (LLM calls, tools, retrieval)
- Cost and latency tracking
- Async batching and non-blocking ingestion
- Simple, idiomatic Go API

## Install

```bash
go get github.com/traceaihq/traceai-go
```

## Quickstart

```go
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
		Success:  true,
	})

	trace.End(true, "")
	fmt.Printf("trace sent: %s\n", trace.ID())
}
```

## API Reference

### Client

```go
client := traceai.NewClient(traceai.Config{
	BaseURL:       "http://localhost:8080",
	APIKey:        "dev-key",
	HTTPTimeout:   10 * time.Second,
	BatchSize:     10,
	FlushInterval: 2 * time.Second,
	QueueSize:     1000,
})
```

`Config` supports:

- `BaseURL string`
- `APIKey string`
- `HTTPTimeout time.Duration`
- `BatchSize int`
- `FlushInterval time.Duration`
- `QueueSize int`

If a value is omitted or zero, the client applies defaults:

- `HTTPTimeout`: `10s`
- `BatchSize`: `20`
- `FlushInterval`: `2s`
- `QueueSize`: `1000`

Close the client to stop accepting new events and flush any buffered events:

```go
err := client.Close(context.Background())
```

### Trace lifecycle

```go
ctx, trace := traceai.StartTrace(ctx, client, traceai.StartTraceOptions{
	WorkflowName: "summarize_support_ticket",
	UserID:       "user_123",
	Metadata: map[string]string{
		"env": "dev",
	},
})
```

Fetch a trace from context:

```go
trace, ok := traceai.FromContext(ctx)
```

Log a step:

```go
trace.LogStep(traceai.StepOptions{
	StepName: "llm_summary",
	Input:    "Summarize this support ticket in 3 bullet points.",
	Output:   "• Login issue\n• Affected mobile only\n• Resolved by password reset",
	Model:    "gpt-4.1-mini",
	Latency:  120 * time.Millisecond,
	CostUSD:  0.0018,
	Success:  true,
	Metadata: map[string]string{
		"provider": "openai",
	},
})
```

Record a tool or retrieval step:

```go
trace.LogStep(traceai.StepOptions{
	StepName: "ticket_lookup",
	ToolName: "postgres_search",
	Input:    "ticket_id=abc123",
	Output:   `{"status":"resolved"}`,
	Latency:  40 * time.Millisecond,
	CostUSD:  0,
	Success:  true,
})
```

End the trace and retrieve its generated ID:

```go
trace.End(true, "")
fmt.Println(trace.ID())
```

Optional helper:

```go
result, err := trace.CaptureStep("llm_call", func() (string, error) {
	return callLLM(prompt)
}, traceai.StepOptions{
	Input:   prompt,
	Model:   "gpt-4.1-mini",
	CostUSD: 0.002,
})
```

`CaptureStep` measures latency, copies the returned output into the step payload, marks success when `err == nil`, and records the error string automatically when the function fails.

## Event delivery

TraceAI batches events asynchronously and sends them to:

```text
POST /ingest
```

The payload shape is:

```json
{
  "events": [
    {
      "type": "trace_started",
      "trace_id": "abc123",
      "timestamp": "2026-03-19T18:00:00Z",
      "payload": {
        "workflow_name": "summarize_support_ticket",
        "user_id": "user_123",
        "metadata": {
          "env": "dev"
        }
      }
    },
    {
      "type": "step_logged",
      "trace_id": "abc123",
      "timestamp": "2026-03-19T18:00:00Z",
      "payload": {
        "step_name": "llm_summary",
        "input": "Summarize this support ticket in 3 bullet points.",
        "output": "• Login issue\n• Affected mobile only\n• Resolved by password reset",
        "model": "gpt-4.1-mini",
        "latency_ms": 120,
        "cost_usd": 0.0018,
        "success": true,
        "metadata": {
          "provider": "openai"
        },
        "sequence": 1
      }
    }
  ]
}
```

Current MVP tradeoffs:

- In-memory queue only
- No retries
- No automatic cost calculation
- Events are dropped when the queue is full and a log line is emitted
- Flush failures are logged and not retried
- Close waits for the queue worker to drain until the provided context expires

## License

MIT
