# AGENTS.md

## Purpose
This repository contains the Go SDK for TraceAI.

Follow the README for product positioning and developer-facing messaging.
Use this file for implementation guidance, architecture constraints, and coding expectations.

## Repo identity
- Product name: TraceAI
- Module path: `github.com/traceaihq/traceai-go`
- Package name: `traceai`

## Primary goal
Build a lightweight, idiomatic Go SDK for tracing and debugging AI workflows.

The SDK should let developers:
- create a client
- start a trace
- log steps
- end a trace
- send trace events asynchronously to a backend ingest endpoint

## Non-goals
Do not build:
- a UI
- a backend service
- an orchestration engine
- OpenTelemetry integration
- framework-specific wrappers
- enterprise auth
- complex plugin systems
- distributed infra assumptions (Kafka, Redis, etc.)

## Expected files
The repo should contain, at minimum:

- `go.mod`
- `README.md`
- `LICENSE`
- `client.go`
- `trace.go`
- `models.go`
- `queue.go`
- `example/main.go`

Optional if straightforward:
- `capture.go`
- tests
- basic GitHub Actions workflow

## Public API requirements

### Client
Implement:

- `NewClient(Config) *Client`
- `(*Client).Close(context.Context) error`

`Config` should support:
- `BaseURL string`
- `APIKey string`
- `HTTPTimeout time.Duration`
- `BatchSize int`
- `FlushInterval time.Duration`
- `QueueSize int`

Behavior:
- owns an async event queue
- batches events
- sends them to `POST /ingest`
- uses bearer auth when `APIKey` is set
- supports graceful shutdown and flush on close

### Trace lifecycle
Implement:

- `StartTrace(ctx, client, opts) (context.Context, *Trace)`
- `FromContext(ctx) (*Trace, bool)`
- `(*Trace).LogStep(opts)`
- `(*Trace).End(success bool, errMsg string)`

Behavior:
- generates a trace ID
- emits `trace_started`
- emits `step_logged`
- emits `trace_ended`
- keeps step sequence numbers
- accumulates total cost
- is safe for concurrent use
- ignores writes after `End`

### Optional helper
If it stays simple, add:
- `(*Trace).CaptureStep(...)`

This helper is optional and should not complicate the main API.

## Event model
Support these event types:
- `trace_started`
- `step_logged`
- `trace_ended`

Use JSON-serializable structs with consistent JSON tags.

The ingest payload shape should be:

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