package feedkit

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

const waitFor = 2 * time.Second

// newTestReceiver is a receiver that retries almost immediately.
func newTestReceiver() *Receiver {
	r := NewReceiver("test")
	r.retry = time.Millisecond
	return r
}

func TestReceiverStartRunsConnectUntilStopped(t *testing.T) {
	r := newTestReceiver()
	started := make(chan struct{})
	finished := make(chan struct{})

	r.Start(func(ctx context.Context) error {
		close(started)
		<-ctx.Done()
		close(finished)
		return ctx.Err()
	})

	waitClosed(t, started)
	if !r.Active() {
		t.Fatal("Active = false while running")
	}

	r.Stop()
	waitClosed(t, finished)
	if r.Active() {
		t.Fatal("Active = true after Stop")
	}
}

func TestReceiverStartIsIdempotent(t *testing.T) {
	r := newTestReceiver()
	var calls atomic.Int32
	block := func(ctx context.Context) error {
		calls.Add(1)
		<-ctx.Done()
		return nil
	}

	r.Start(block)
	r.Start(block)
	r.Start(block)
	defer r.Stop()

	timeout := time.After(waitFor)
	for calls.Load() == 0 {
		select {
		case <-timeout:
			t.Fatal("connect never ran")
		case <-time.After(time.Millisecond):
		}
	}
	time.Sleep(20 * time.Millisecond)
	if n := calls.Load(); n != 1 {
		t.Fatalf("connect ran %d times, want 1", n)
	}
}

func TestReceiverReconnectsAfterFailureAndAfterCleanClose(t *testing.T) {
	r := newTestReceiver()
	var calls atomic.Int32
	third := make(chan struct{})

	r.Start(func(ctx context.Context) error {
		switch calls.Add(1) {
		case 1:
			return errors.New("dial failed")
		case 2:
			return nil // closed by the server
		default:
			close(third)
			<-ctx.Done()
			return nil
		}
	})
	defer r.Stop()

	waitClosed(t, third)
}

func TestReceiverStopWhileWaitingToRetry(t *testing.T) {
	r := NewReceiver("test") // the real retry delay: Stop must not wait for it
	failed := make(chan struct{})
	var once atomic.Bool

	r.Start(func(context.Context) error {
		if once.CompareAndSwap(false, true) {
			close(failed)
		}
		return errors.New("dial failed")
	})
	waitClosed(t, failed)

	done := make(chan struct{})
	go func() { r.Stop(); close(done) }()
	waitClosed(t, done)

	if r.Active() {
		t.Fatal("Active = true after Stop")
	}
}

func TestReceiverRestartsAfterStop(t *testing.T) {
	r := newTestReceiver()
	var calls atomic.Int32
	first := make(chan struct{})
	second := make(chan struct{})
	connect := func(ctx context.Context) error {
		switch calls.Add(1) {
		case 1:
			close(first)
		case 2:
			close(second)
		}
		<-ctx.Done()
		return nil
	}

	r.Start(connect)
	waitClosed(t, first)
	r.Stop()
	r.Start(connect)
	defer r.Stop()

	waitClosed(t, second)
	if !r.Active() {
		t.Fatal("Active = false after restart")
	}
}

func TestReceiverStopWhenNotRunningIsNoop(t *testing.T) {
	r := newTestReceiver()
	r.Stop()
	if r.Active() {
		t.Fatal("Active = true for a receiver never started")
	}
}

func waitClosed(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(waitFor):
		t.Fatal("timed out")
	}
}
