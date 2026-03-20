package traceai

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type traceContextKey struct{}

type Trace struct {
	client       *Client
	traceID      string
	workflowName string
	userID       string
	metadata     map[string]string

	startedAt time.Time

	mu        sync.Mutex
	sequence  int
	totalCost float64
	ended     bool
}

type StartTraceOptions struct {
	WorkflowName string
	UserID       string
	Metadata     map[string]string
}

type StepOptions struct {
	StepName string
	Input    string
	Output   string
	Model    string
	ToolName string
	Latency  time.Duration
	CostUSD  float64
	Success  bool
	Error    string
	Metadata map[string]string
}

func StartTrace(ctx context.Context, client *Client, opts StartTraceOptions) (context.Context, *Trace) {
	t := &Trace{
		client:       client,
		traceID:      newTraceID(),
		workflowName: opts.WorkflowName,
		userID:       opts.UserID,
		metadata:     opts.Metadata,
		startedAt:    time.Now().UTC(),
	}

	client.enqueue(Event{
		Type:      EventTraceStarted,
		TraceID:   t.traceID,
		Timestamp: t.startedAt,
		Payload: TraceStartedPayload{
			WorkflowName: opts.WorkflowName,
			UserID:       opts.UserID,
			Metadata:     opts.Metadata,
		},
	})

	ctx = context.WithValue(ctx, traceContextKey{}, t)
	return ctx, t
}

func FromContext(ctx context.Context) (*Trace, bool) {
	t, ok := ctx.Value(traceContextKey{}).(*Trace)
	return t, ok
}

func (t *Trace) ID() string {
	return t.traceID
}

func (t *Trace) LogStep(opts StepOptions) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.ended {
		return
	}

	t.sequence++
	t.totalCost += opts.CostUSD

	t.client.enqueue(Event{
		Type:      EventStepLogged,
		TraceID:   t.traceID,
		Timestamp: time.Now().UTC(),
		Payload: StepPayload{
			StepName:  opts.StepName,
			Input:     opts.Input,
			Output:    opts.Output,
			Model:     opts.Model,
			ToolName:  opts.ToolName,
			LatencyMS: opts.Latency.Milliseconds(),
			CostUSD:   opts.CostUSD,
			Success:   opts.Success,
			Error:     opts.Error,
			Metadata:  opts.Metadata,
			Sequence:  t.sequence,
		},
	})
}

func (t *Trace) End(success bool, errMsg string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.ended {
		return
	}
	t.ended = true

	duration := time.Since(t.startedAt)

	t.client.enqueue(Event{
		Type:      EventTraceEnded,
		TraceID:   t.traceID,
		Timestamp: time.Now().UTC(),
		Payload: TraceEndedPayload{
			DurationMS: duration.Milliseconds(),
			TotalCost:  t.totalCost,
			Success:    success,
			Error:      errMsg,
		},
	})
}

func newTraceID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (t *Trace) CaptureStep(stepName string, fn func() (output string, err error), opts StepOptions) (string, error) {
	start := time.Now()
	output, err := fn()

	opts.StepName = stepName
	opts.Output = output
	opts.Latency = time.Since(start)
	opts.Success = err == nil
	if err != nil {
		opts.Error = err.Error()
	}

	t.LogStep(opts)
	return output, err
}
