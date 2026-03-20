package traceai

import (
	"context"
	"log"
	"sync"
	"time"
)

type eventQueue struct {
	client        *Client
	batchSize     int
	flushInterval time.Duration

	ch     chan Event
	stopCh chan struct{}
	doneCh chan struct{}
	wg     sync.WaitGroup

	mu     sync.Mutex
	buffer []Event
}

func newEventQueue(client *Client, batchSize int, flushInterval time.Duration, queueSize int) *eventQueue {
	return &eventQueue{
		client:        client,
		batchSize:     batchSize,
		flushInterval: flushInterval,
		ch:            make(chan Event, queueSize),
		stopCh:        make(chan struct{}),
		doneCh:        make(chan struct{}),
		buffer:        make([]Event, 0, batchSize),
	}
}

func (q *eventQueue) start() {
	q.wg.Add(1)
	go q.run()
}

func (q *eventQueue) stop(ctx context.Context) error {
	close(q.stopCh)

	done := make(chan struct{})
	go func() {
		q.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (q *eventQueue) enqueue(evt Event) {
	select {
	case q.ch <- evt:
	default:
		log.Printf("iowatch: event queue full, dropping event type=%s trace_id=%s", evt.Type, evt.TraceID)
	}
}

func (q *eventQueue) run() {
	defer q.wg.Done()
	defer close(q.doneCh)

	ticker := time.NewTicker(q.flushInterval)
	defer ticker.Stop()

	for {
		select {
		case evt := <-q.ch:
			q.mu.Lock()
			q.buffer = append(q.buffer, evt)
			shouldFlush := len(q.buffer) >= q.batchSize
			q.mu.Unlock()

			if shouldFlush {
				q.flushWithTimeout()
			}

		case <-ticker.C:
			q.flushWithTimeout()

		case <-q.stopCh:
			// Drain remaining events before exit.
			for {
				select {
				case evt := <-q.ch:
					q.mu.Lock()
					q.buffer = append(q.buffer, evt)
					q.mu.Unlock()
				default:
					q.flushWithTimeout()
					return
				}
			}
		}
	}
}

func (q *eventQueue) flushWithTimeout() {
	q.mu.Lock()
	if len(q.buffer) == 0 {
		q.mu.Unlock()
		return
	}

	events := make([]Event, len(q.buffer))
	copy(events, q.buffer)
	q.buffer = q.buffer[:0]
	q.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := q.client.sendBatch(ctx, events); err != nil {
		log.Printf("iowatch: failed to flush events: %v", err)
	}
}
