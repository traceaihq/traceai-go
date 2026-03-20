package traceai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"
)

type eventQueue struct {
	config        Config
	httpClient    *http.Client
	events        chan event
	closing       chan struct{}
	closeRequest  chan context.Context
	done          chan struct{}
	closeOnce     sync.Once
	startLoopOnce sync.Once
}

func newEventQueue(config Config, batchSize int, flushInterval time.Duration) *eventQueue {
	q := &eventQueue{
		config: config,
		httpClient: &http.Client{
			Timeout: config.HTTPTimeout,
		},
		events:       make(chan event, config.QueueSize),
		closing:      make(chan struct{}),
		closeRequest: make(chan context.Context, 1),
		done:         make(chan struct{}),
	}

	q.startLoopOnce.Do(func() {
		go q.run(batchSize, flushInterval)
	})

	return q
}

func (q *eventQueue) enqueue(evt event) {
	select {
	case <-q.closing:
		return
	case <-q.done:
		return
	default:
	}

	select {
	case q.events <- evt:
	default:
		// Drop when the queue is full to keep instrumentation non-blocking.
	}
}

func (q *eventQueue) close(ctx context.Context) error {
	var err error

	q.closeOnce.Do(func() {
		// Mark the queue as closing before handing the worker the caller's
		// shutdown context so no new events are accepted during the final drain.
		close(q.closing)
		q.closeRequest <- ctx
		select {
		case <-q.done:
		case <-ctx.Done():
			err = ctx.Err()
		}
	})

	return err
}

func (q *eventQueue) run(batchSize int, flushInterval time.Duration) {
	defer close(q.done)

	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	batch := make([]event, 0, batchSize)

	flush := func(ctx context.Context) {
		if len(batch) == 0 {
			return
		}
		_ = q.sendBatch(ctx, batch)
		batch = batch[:0]
	}

	for {
		select {
		case evt := <-q.events:
			batch = append(batch, evt)
			if len(batch) >= batchSize {
				flush(context.Background())
			}
		case <-ticker.C:
			flush(context.Background())
		case <-q.closing:
			closeCtx := <-q.closeRequest
			if closeCtx == nil {
				closeCtx = context.Background()
			}
			drain := true
			for drain {
				select {
				case evt := <-q.events:
					batch = append(batch, evt)
				default:
					drain = false
				}
			}
			flush(closeCtx)
			return
		}
	}
}

func (q *eventQueue) sendBatch(ctx context.Context, events []event) error {
	if len(events) == 0 || strings.TrimSpace(q.config.BaseURL) == "" {
		return nil
	}

	body, err := json.Marshal(ingestRequest{Events: events})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(q.config.BaseURL, "/")+"/ingest", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if q.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+q.config.APIKey)
	}

	resp, err := q.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errors.New(resp.Status)
	}

	return nil
}
