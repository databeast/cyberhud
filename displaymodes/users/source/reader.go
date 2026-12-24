package source

import (
	"sync"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// The intervals of a Reader's background loop.
const (
	// RefreshInterval is how often a Reader whose host reports session changes
	// reads anyway, so the idle times, which no event announces, stay current.
	RefreshInterval = 5 * time.Second
	// PollInterval is how often a Reader whose host reports no changes reads, so
	// a login or logout shows within a couple of seconds.
	PollInterval = 2 * time.Second
)

// Reading is one read of the host's sessions, or why it failed. After a failed
// read it keeps the sessions of the last good one.
type Reading struct {
	Sessions []host.Session
	Err      error
}

// Lister reads the host's sessions. ReadHost is the production lister.
type Lister func() ([]host.Session, error)

// Watcher calls notify when the host's sessions change, until the returned stop
// function is called. WatchHost is the production watcher; it returns an error
// when the host has no way to say.
type Watcher func(notify func()) (stop func(), err error)

// ReadHost reads the host's sessions.
func ReadHost() ([]host.Session, error) { return host.Sessions() }

// WatchHost watches the host's sessions for changes.
func WatchHost(notify func()) (func(), error) { return host.WatchSessions(notify) }

// Reader keeps the session list current: a background loop reads the host off
// the render path, on every change the host reports and on an interval besides,
// and rendering reads the latest. Each instance owns one.
type Reader struct {
	list  Lister
	watch Watcher

	mu      sync.Mutex
	latest  Reading
	read    bool
	stop    chan struct{}
	poke    chan struct{}
	unwatch func()
}

// NewReader returns a reader that reads with list and watches with watch (nil
// for none). It reads nothing until Start or Read.
func NewReader(list Lister, watch Watcher) *Reader {
	return &Reader{list: list, watch: watch}
}

// Start takes a reading synchronously, starts watching the host, and starts the
// background loop. Idempotent.
func (r *Reader) Start() {
	r.mu.Lock()
	if r.stop != nil {
		r.mu.Unlock()
		return
	}
	stop, poke := make(chan struct{}), make(chan struct{}, 1)
	r.stop, r.poke = stop, poke
	r.mu.Unlock()

	interval := PollInterval
	if r.watch != nil {
		if unwatch, err := r.watch(r.Refresh); err == nil {
			r.mu.Lock()
			r.unwatch = unwatch
			r.mu.Unlock()
			interval = RefreshInterval
		}
	}
	r.Read()
	go r.loop(interval, stop, poke)
}

// Stop stops the background loop and the watch. Idempotent.
func (r *Reader) Stop() {
	r.mu.Lock()
	stop, unwatch := r.stop, r.unwatch
	r.stop, r.poke, r.unwatch = nil, nil, nil
	r.mu.Unlock()
	if unwatch != nil {
		unwatch()
	}
	if stop != nil {
		close(stop)
	}
}

// Refresh asks the loop for a pass now, without waiting for it. It does nothing
// while stopped.
func (r *Reader) Refresh() {
	r.mu.Lock()
	poke := r.poke
	r.mu.Unlock()
	if poke == nil {
		return
	}
	select {
	case poke <- struct{}{}:
	default: // a pass is already pending
	}
}

func (r *Reader) loop(interval time.Duration, stop <-chan struct{}, poke <-chan struct{}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		case <-poke:
		}
		r.Read()
	}
}

// Read takes one reading and stores it as the latest. The host call runs
// outside the lock so rendering never waits on it.
func (r *Reader) Read() {
	sessions, err := r.list()
	r.mu.Lock()
	defer r.mu.Unlock()
	if err != nil {
		r.latest = Reading{Sessions: r.latest.Sessions, Err: err}
	} else {
		r.latest = Reading{Sessions: sessions}
	}
	r.read = true
}

// Latest returns the latest reading, and whether there has been one.
func (r *Reader) Latest() (Reading, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.latest, r.read
}
