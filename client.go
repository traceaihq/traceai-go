package traceai

import (
	"context"
	"time"
)

const (
	defaultHTTPTimeout   = 5 * time.Second
	defaultBatchSize     = 20
	defaultFlushInterval = 1 * time.Second
	defaultQueueSize     = 1000
)

// Client sends trace events to the TraceAI ingest API.
type Client struct {
	config Config
	queue  *eventQueue
}

// NewClient creates a client with an asynchronous in-memory event queue.
func NewClient(config Config) *Client {
	if config.HTTPTimeout <= 0 {
		config.HTTPTimeout = defaultHTTPTimeout
	}
	if config.BatchSize <= 0 {
		config.BatchSize = defaultBatchSize
	}
	if config.FlushInterval <= 0 {
		config.FlushInterval = defaultFlushInterval
	}
	if config.QueueSize <= 0 {
		config.QueueSize = defaultQueueSize
	}

	client := &Client{config: config}
	client.queue = newEventQueue(config, config.BatchSize, config.FlushInterval)
	return client
}

// Close begins client shutdown, stops accepting new events, and flushes any
// events that were already queued before returning.
//
// The provided context bounds the final flush. Events attempted after shutdown
// begins are ignored.
func (c *Client) Close(ctx context.Context) error {
	if c == nil || c.queue == nil {
		return nil
	}
	return c.queue.close(ctx)
}

func (c *Client) enqueue(evt event) {
	if c == nil || c.queue == nil {
		return
	}
	c.queue.enqueue(evt)
}
