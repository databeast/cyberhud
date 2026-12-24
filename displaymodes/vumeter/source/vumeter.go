package source

import (
	"sync"
	"time"

	"github.com/databeast/cyberhud/runtime/audio"
)

// RetryInterval is how long the feed waits before trying the audio server
// again after it could not be reached or the connection ended.
const RetryInterval = 3 * time.Second

// Feed is a live source of per-channel peak levels. The audio runtime's
// meter is the production feed; tests swap in a scripted one.
type Feed interface {
	// Levels returns the latest peak per channel, each 0 to 1 on a linear
	// amplitude scale.
	Levels() []float32
	// Done is closed when the feed stops delivering.
	Done() <-chan struct{}
	// Close releases the feed.
	Close() error
}

// Opener connects a feed. audio-backed openAudio is the production opener.
type Opener func() (Feed, error)

// state owns the vumeter mode's connection lifecycle: a background loop that
// keeps a feed open (reconnecting when the server is missing or goes away),
// and the current feed that rendering reads.
var state = struct {
	sync.Mutex
	open   Opener
	cur    Feed
	failed bool
	stop   chan struct{}
}{open: openAudio}

// Activate starts the background connection loop. Idempotent.
func Activate() {
	state.Lock()
	if state.stop != nil {
		state.Unlock()
		return
	}
	stop := make(chan struct{})
	state.stop = stop
	state.Unlock()
	go run(stop)
}

// Deactivate stops the connection loop and closes the feed. Idempotent.
func Deactivate() {
	state.Lock()
	stop := state.stop
	state.stop = nil
	state.Unlock()
	if stop != nil {
		close(stop)
	}
}

// run keeps a feed open until stop is closed.
func run(stop <-chan struct{}) {
	for {
		state.Lock()
		open := state.open
		state.Unlock()

		f, err := open()

		state.Lock()
		if err == nil {
			state.cur, state.failed = f, false
		} else {
			state.cur, state.failed = nil, true
		}
		state.Unlock()

		if err == nil {
			select {
			case <-f.Done():
			case <-stop:
			}
			state.Lock()
			state.cur = nil
			state.Unlock()
			_ = f.Close()
		}

		select {
		case <-stop:
			return
		case <-time.After(RetryInterval):
		}
	}
}

// Latest returns the connection status and the latest peak per channel, each
// 0 to 1 on a linear amplitude scale. The levels are empty unless the status
// is StatusLive.
func Latest() (Status, []float32) {
	state.Lock()
	f, failed := state.cur, state.failed
	state.Unlock()
	switch {
	case f != nil:
		return StatusLive, f.Levels()
	case failed:
		return StatusUnavailable, nil
	}
	return StatusConnecting, nil
}

// SetOpener replaces the opener and resets the connection state (for tests).
// It does not start the loop; call Activate.
func SetOpener(open Opener) {
	state.Lock()
	state.open = open
	state.cur, state.failed = nil, false
	state.Unlock()
}

// SetFeed makes f the current feed, as if the connection loop had opened it,
// without starting the loop (for tests). A nil f clears the feed.
func SetFeed(f Feed) {
	state.Lock()
	state.cur, state.failed = f, false
	state.Unlock()
}

// SetUnavailable makes the status StatusUnavailable, as if the server could
// not be reached, without starting the loop (for tests).
func SetUnavailable() {
	state.Lock()
	state.cur, state.failed = nil, true
	state.Unlock()
}

// liveFeed is the production feed: a connection to the audio server and the
// level meter opened on it.
type liveFeed struct {
	conn *audio.Conn
	m    *audio.Meter
}

func openAudio() (Feed, error) {
	c, err := audio.Open(audio.Options{ClientName: "cyberhud"})
	if err != nil {
		return nil, err
	}
	m, err := c.OpenMeter(audio.MeterOptions{})
	if err != nil {
		_ = c.Close()
		return nil, err
	}
	return &liveFeed{conn: c, m: m}, nil
}

func (f *liveFeed) Levels() []float32    { return f.m.Levels() }
func (f *liveFeed) Done() <-chan struct{} { return f.m.Done() }
func (f *liveFeed) Close() error          { _ = f.m.Close(); return f.conn.Close() }
