package feedkit

import (
	"context"
	"log"
	"sync"
	"time"
)

// RetryDelay is how long a Receiver waits before reconnecting after a failed
// or lost connection.
const RetryDelay = 5 * time.Second

// ConnectFunc is a protocol's connection. It connects, reads messages into its
// buffer (see PushMessage), and blocks until the connection is lost or ctx is
// cancelled. A non-nil error is logged and the receiver retries after
// RetryDelay. Returning because ctx was cancelled ends the receiver whatever
// the error.
type ConnectFunc func(ctx context.Context) error

// Receiver runs a ConnectFunc on a background goroutine and reconnects after
// every failure. The zero value is not usable; create one with NewReceiver.
type Receiver struct {
	name  string
	retry time.Duration

	mu     sync.Mutex
	cancel context.CancelFunc // non-nil while running
}

// NewReceiver creates a stopped receiver. name labels its log lines (for
// example "zmq").
func NewReceiver(name string) *Receiver {
	return &Receiver{name: name, retry: RetryDelay}
}

// Start runs connect in the background. It does nothing when the receiver is
// already running.
func (r *Receiver) Start(connect ConnectFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	go r.run(ctx, connect)
}

// Stop ends the background goroutine and its connection. It does nothing when
// the receiver is not running.
func (r *Receiver) Stop() {
	r.mu.Lock()
	cancel := r.cancel
	r.cancel = nil
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Active reports whether the receiver is running.
func (r *Receiver) Active() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cancel != nil
}

// run connects, and reconnects after RetryDelay, until ctx is cancelled.
func (r *Receiver) run(ctx context.Context, connect ConnectFunc) {
	for ctx.Err() == nil {
		err := connect(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.Printf("[cyberhudd] %s receiver: %v; retrying in %s", r.name, err, r.retry)
		} else {
			log.Printf("[cyberhudd] %s receiver: connection closed; retrying in %s", r.name, r.retry)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(r.retry):
		}
	}
}
