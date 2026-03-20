package traceai

import "time"

type EventType string

const (
	EventTraceStarted EventType = "trace_started"
	EventStepLogged   EventType = "step_logged"
	EventTraceEnded   EventType = "trace_ended"
)

type Event struct {
	Type      EventType `json:"type"`
	TraceID   string    `json:"trace_id"`
	Timestamp time.Time `json:"timestamp"`
	Payload   any       `json:"payload"`
}

type TraceStartedPayload struct {
	WorkflowName string            `json:"workflow_name"`
	UserID       string            `json:"user_id,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

type StepPayload struct {
	StepName  string            `json:"step_name"`
	Input     string            `json:"input,omitempty"`
	Output    string            `json:"output,omitempty"`
	Model     string            `json:"model,omitempty"`
	ToolName  string            `json:"tool_name,omitempty"`
	LatencyMS int64             `json:"latency_ms,omitempty"`
	CostUSD   float64           `json:"cost_usd,omitempty"`
	Success   bool              `json:"success"`
	Error     string            `json:"error,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	Sequence  int               `json:"sequence"`
}

type TraceEndedPayload struct {
	DurationMS int64   `json:"duration_ms"`
	TotalCost  float64 `json:"total_cost"`
	Success    bool    `json:"success"`
	Error      string  `json:"error,omitempty"`
}

type IngestRequest struct {
	Events []Event `json:"events"`
}
