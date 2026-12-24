package source

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// fakeFeed is a feed the test can end.
type fakeFeed struct {
	levels []float32
	done   chan struct{}
	once   sync.Once
	closed chan struct{}
}

func newFakeFeed(levels ...float32) *fakeFeed {
	return &fakeFeed{levels: levels, done: make(chan struct{}), closed: make(chan struct{})}
}

func (f *fakeFeed) Levels() []float32    { return f.levels }
func (f *fakeFeed) Done() <-chan struct{} { return f.done }
func (f *fakeFeed) Close() error          { f.once.Do(func() { close(f.closed) }); return nil }
func (f *fakeFeed) end()                  { close(f.done) }

// waitStatus polls until the status is want or two seconds pass.
func waitStatus(t *testing.T, want Status) []float32 {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if st, l := Latest(); st == want {
			return l
		}
		time.Sleep(2 * time.Millisecond)
	}
	st, _ := Latest()
	t.Fatalf("status = %v, want %v", st, want)
	return nil
}

func TestLatestBeforeConnecting(t *testing.T) {
	SetOpener(func() (Feed, error) { return nil, errors.New("unused") })
	if st, l := Latest(); st != StatusConnecting || l != nil {
		t.Fatalf("Latest = %v, %v, want connecting", st, l)
	}
}

func TestLiveFeedAndShutdown(t *testing.T) {
	f := newFakeFeed(0.5, 0.25)
	SetOpener(func() (Feed, error) { return f, nil })
	Activate()
	t.Cleanup(Deactivate)

	l := waitStatus(t, StatusLive)
	if len(l) != 2 || l[0] != 0.5 || l[1] != 0.25 {
		t.Fatalf("levels = %v", l)
	}

	Deactivate()
	select {
	case <-f.closed:
	case <-time.After(2 * time.Second):
		t.Fatal("feed not closed by Deactivate")
	}
}

func TestUnavailableThenRecovers(t *testing.T) {
	f := newFakeFeed(0.1)
	calls := 0
	var mu sync.Mutex
	SetOpener(func() (Feed, error) {
		mu.Lock()
		defer mu.Unlock()
		calls++
		if calls == 1 {
			return nil, errors.New("no server")
		}
		return f, nil
	})
	Activate()
	t.Cleanup(Deactivate)

	waitStatus(t, StatusUnavailable)
	if RetryInterval > 10*time.Second {
		t.Skip("retry interval too long for this test")
	}
	deadline := time.Now().Add(RetryInterval + 2*time.Second)
	for time.Now().Before(deadline) {
		if st, _ := Latest(); st == StatusLive {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("never recovered after the server appeared")
}

func TestEndedFeedIsReopened(t *testing.T) {
	first := newFakeFeed(0.9)
	second := newFakeFeed(0.2)
	feeds := make(chan *fakeFeed, 2)
	feeds <- first
	feeds <- second
	SetOpener(func() (Feed, error) { return <-feeds, nil })
	Activate()
	t.Cleanup(Deactivate)

	if l := waitStatus(t, StatusLive); l[0] != 0.9 {
		t.Fatalf("first levels = %v", l)
	}
	first.end()
	select {
	case <-first.closed:
	case <-time.After(2 * time.Second):
		t.Fatal("ended feed not closed")
	}
	deadline := time.Now().Add(RetryInterval + 2*time.Second)
	for time.Now().Before(deadline) {
		if st, l := Latest(); st == StatusLive && l[0] == 0.2 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("ended feed was not reopened")
}
