<p align="center">
  <h1 align="center">TraceAI</h1>
  <p align="center">
    Debug your AI workflows like code.
  </p>
  <p align="center">
    <a href="#">Docs</a> •
    <a href="#">Quickstart</a> •
    <a href="#">Examples</a>
  </p>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/go-1.20+-blue.svg" />
  <img src="https://img.shields.io/badge/license-MIT-green.svg" />
  <img src="https://img.shields.io/badge/status-MVP-orange.svg" />
</p>

---

## 🚀 What is TraceAI?

TraceAI is a lightweight Go SDK for **tracing and debugging AI workflows**.

See every step:
- prompts  
- outputs  
- latency  
- cost  

All in one place.

---

## ⚡ Why developers use TraceAI

- 🐛 Debug bad AI outputs fast  
- 🔍 Understand multi-step workflows  
- 💸 Track LLM costs per request  
- ⚡ Works with any stack (no lock-in)  

> Stop guessing why your AI behaves weirdly.

---

## 👀 Example (this is all you need)

```go
package main

import (
	"context"
	"time"

	"github.com/traceaihq/traceai-go"
)

func main() {
	client := traceai.NewClient(traceai.Config{
		BaseURL: "http://localhost:8080",
		APIKey:  "your-api-key",
	})
	defer client.Close(context.Background())

	ctx := context.Background()

	ctx, trace := traceai.StartTrace(ctx, client, traceai.StartTraceOptions{
		WorkflowName: "summarize_ticket",
	})

	start := time.Now()

	trace.LogStep(traceai.StepOptions{
		StepName: "llm_call",
		Input:    "Summarize this support ticket",
		Output:   "• Login issue\n• Mobile only",
		Model:    "gpt-4.1-mini",
		Latency:  time.Since(start),
		CostUSD:  0.002,
		Success:  true,
	})

	trace.End(true, "")
}
```

---

## ⚡ Install

```bash
go get github.com/traceaihq/traceai-go
```

---

## 🧠 How it works

```
User Request
   ↓
[ Step 1: Prompt ]
   ↓
[ Step 2: LLM Call ]
   ↓
[ Step 3: Tool Call ]
   ↓
TraceAI logs everything
```

---

## 🧩 Features

- 🔍 Trace every workflow execution  
- 🧠 Step-level logging (input/output/model)  
- 💸 Cost tracking  
- ⏱️ Latency measurement  
- 🔁 Replay-ready traces  
- ⚡ Async + non-blocking  

---

## 🔁 Cleaner instrumentation

```go
result, err := trace.CaptureStep("generate_summary", func() (string, error) {
	return callLLM(prompt)
}, traceai.StepOptions{
	Input:   prompt,
	Model:   "gpt-4.1-mini",
	CostUSD: 0.002,
})
```

---

## ⚙️ Configuration

```go
client := traceai.NewClient(traceai.Config{
	BaseURL: "http://localhost:8080",
	APIKey:  "your-api-key",
})
```

---

## 📡 Backend (required)

TraceAI sends events to:

```
POST /ingest
```

You store and visualize traces however you want.

---

## 🧭 Philosophy

TraceAI is:

- Minimal  
- Fast  
- Framework-agnostic  
- Built for real production debugging  

Not another abstraction layer.

---

## ⚠️ MVP Status

This is an early version. Expect:

- No retries yet  
- In-memory queue only  
- No auto cost calculation  

---

## 🛣️ Roadmap

- Retry + durable queue  
- OpenAI / Anthropic wrappers  
- HTTP middleware  
- Prompt versioning  
- Full trace UI  

---

## ⭐ Support the project

If this helps you, give it a star ⭐

---

## 🤝 Contributing

PRs welcome. Keep it simple and idiomatic.

---

## 📄 License

MIT