package traceai

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type traceContextKey struct{}

// Trace represents a single workflow execution.
type Trace struct {
	client *Client
	id     string

	mu        sync.Mutex
	ended     bool
	steps     int
	totalCost float64
}

// StartTrace creates a trace, stores it in the returned context, and emits a trace_started event.
func StartTrace(ctx context.Context, client *Client, opts StartTraceOptions) (context.Context, *Trace) {
	trace := &Trace{
		client: client,
		id:     newTraceID(),
	}

	trace.emit(event{
		Type:      eventTypeTraceStarted,
		TraceID:   trace.id,
		Timestamp: time.Now().UTC(),
		Payload: traceStartedPayload{
			WorkflowName: opts.WorkflowName,
			UserID:       opts.UserID,
			Metadata:     opts.Metadata,
		},
	})

	return context.WithValue(ctx, traceContextKey{}, trace), trace
}

// FromContext extracts a trace from context.
func FromContext(ctx context.Context) (*Trace, bool) {
	trace, ok := ctx.Value(traceContextKey{}).(*Trace)
	return trace, ok
}

// LogStep emits a step_logged event. Calls after End are ignored.
func (t *Trace) LogStep(opts StepOptions) {
	if t == nil {
		return
	}

	t.mu.Lock()
	if t.ended {
		t.mu.Unlock()
		return
	}

	t.steps++
	sequence := t.steps
	t.totalCost += opts.CostUSD
	totalCost := t.totalCost
	t.mu.Unlock()

	t.emit(event{
		Type:      eventTypeStepLogged,
		TraceID:   t.id,
		Timestamp: time.Now().UTC(),
		Payload: stepLoggedPayload{
			StepName:  opts.StepName,
			Sequence:  sequence,
			Input:     opts.Input,
			Output:    opts.Output,
			Model:     opts.Model,
			LatencyMS: opts.Latency.Milliseconds(),
			CostUSD:   opts.CostUSD,
			Success:   opts.Success,
			Error:     opts.Error,
			Metadata:  opts.Metadata,
			TotalCost: totalCost,
		},
	})
}

// End emits a trace_ended event. Repeated calls are ignored.
func (t *Trace) End(success bool, errMsg string) {
	if t == nil {
		return
	}

	t.mu.Lock()
	if t.ended {
		t.mu.Unlock()
		return
	}

	t.ended = true
	totalSteps := t.steps
	totalCost := t.totalCost
	t.mu.Unlock()

	t.emit(event{
		Type:      eventTypeTraceEnded,
		TraceID:   t.id,
		Timestamp: time.Now().UTC(),
		Payload: traceEndedPayload{
			Success:      success,
			ErrorMessage: errMsg,
			TotalSteps:   totalSteps,
			TotalCostUSD: totalCost,
		},
	})
}

// CaptureStep runs fn, logs the result as a step, and returns fn's output.
func (t *Trace) CaptureStep(stepName string, fn func() (string, error), opts StepOptions) (string, error) {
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

func (t *Trace) emit(evt event) {
	if t == nil || t.client == nil {
		return
	}
	t.client.enqueue(evt)
}

func newTraceID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		now := time.Now().UTC().UnixNano()
		return hex.EncodeToString([]byte(time.Unix(0, now).Format(time.RFC3339Nano)))
	}
	return hex.EncodeToString(buf[:])
}
