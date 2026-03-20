# TraceAI

Debug your AI workflows like code.

TraceAI is a lightweight Go SDK for tracing and debugging AI workflows. It lets you start traces, log step-level events, and send them asynchronously to a backend ingest endpoint.

## Install

```bash
go get github.com/traceaihq/traceai-go
```

## Quickstart

```go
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
		APIKey:        "your-api-key",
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
		Input:    "Summarize this support ticket",
		Output:   "Prompt prepared",
		Success:  true,
	})

	result, err := trace.CaptureStep("llm_call", func() (string, error) {
		time.Sleep(120 * time.Millisecond)
		return "• Login issue\n• Mobile only", nil
	}, traceai.StepOptions{
		Input:   "Summarize this support ticket",
		Model:   "gpt-4.1-mini",
		CostUSD: 0.002,
	})
	if err != nil {
		trace.End(false, err.Error())
		return
	}

	trace.LogStep(traceai.StepOptions{
		StepName: "store_result",
		Input:    result,
		Output:   "Stored summary",
		Success:  true,
	})

	_ = ctx
	trace.End(true, "")
}
```

## API

### Client

```go
client := traceai.NewClient(traceai.Config{
	BaseURL:       "http://localhost:8080",
	APIKey:        "your-api-key",
	HTTPTimeout:   5 * time.Second,
	BatchSize:     10,
	FlushInterval: time.Second,
	QueueSize:     100,
})
```

`Config` supports:

- `BaseURL string`
- `APIKey string`
- `HTTPTimeout time.Duration`
- `BatchSize int`
- `FlushInterval time.Duration`
- `QueueSize int`

Close the client to flush any buffered events:

```go
err := client.Close(context.Background())
```

### Trace lifecycle

```go
ctx, trace := traceai.StartTrace(ctx, client, traceai.StartTraceOptions{
	WorkflowName: "summarize_ticket",
	UserID:       "user_123",
})
```

Fetch a trace from context:

```go
trace, ok := traceai.FromContext(ctx)
```

Log a step:

```go
trace.LogStep(traceai.StepOptions{
	StepName: "llm_call",
	Input:    "Summarize this support ticket",
	Output:   "• Login issue\n• Mobile only",
	Model:    "gpt-4.1-mini",
	Latency:  120 * time.Millisecond,
	CostUSD:  0.002,
	Success:  true,
})
```

End the trace:

```go
trace.End(true, "")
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
        "workflow_name": "summarize_ticket",
        "user_id": "user_123",
        "metadata": {
          "env": "dev"
        }
      }
    }
  ]
}
```

Current MVP tradeoffs:

- In-memory queue only
- No retries
- No automatic cost calculation
- Events are dropped when the queue is full

## License

MIT
