package traceai

import "time"

const (
	eventTypeTraceStarted = "trace_started"
	eventTypeStepLogged   = "step_logged"
	eventTypeTraceEnded   = "trace_ended"
)

// Config controls client behavior.
type Config struct {
	BaseURL       string
	APIKey        string
	HTTPTimeout   time.Duration
	BatchSize     int
	FlushInterval time.Duration
	QueueSize     int
}

// StartTraceOptions describes a new workflow trace.
type StartTraceOptions struct {
	WorkflowName string                 `json:"workflow_name"`
	UserID       string                 `json:"user_id,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// StepOptions describes a single step within a trace.
type StepOptions struct {
	StepName string                 `json:"step_name"`
	Input    interface{}            `json:"input,omitempty"`
	Output   interface{}            `json:"output,omitempty"`
	Model    string                 `json:"model,omitempty"`
	Latency  time.Duration          `json:"-"`
	CostUSD  float64                `json:"cost_usd,omitempty"`
	Success  bool                   `json:"success"`
	Error    string                 `json:"error,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

type event struct {
	Type      string      `json:"type"`
	TraceID   string      `json:"trace_id"`
	Timestamp time.Time   `json:"timestamp"`
	Payload   interface{} `json:"payload"`
}

type ingestRequest struct {
	Events []event `json:"events"`
}

type traceStartedPayload struct {
	WorkflowName string                 `json:"workflow_name"`
	UserID       string                 `json:"user_id,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

type stepLoggedPayload struct {
	StepName  string                 `json:"step_name"`
	Sequence  int                    `json:"sequence"`
	Input     interface{}            `json:"input,omitempty"`
	Output    interface{}            `json:"output,omitempty"`
	Model     string                 `json:"model,omitempty"`
	LatencyMS int64                  `json:"latency_ms,omitempty"`
	CostUSD   float64                `json:"cost_usd,omitempty"`
	Success   bool                   `json:"success"`
	Error     string                 `json:"error,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	TotalCost float64                `json:"total_cost_usd,omitempty"`
}

type traceEndedPayload struct {
	Success      bool    `json:"success"`
	ErrorMessage string  `json:"error_message,omitempty"`
	TotalSteps   int     `json:"total_steps"`
	TotalCostUSD float64 `json:"total_cost_usd,omitempty"`
}
