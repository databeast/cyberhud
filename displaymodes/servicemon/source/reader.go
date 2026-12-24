package source

import (
	"sync"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// Reading is one read of the host's sockets, or why it failed. After a failed
// read it keeps the sockets of the last good one.
type Reading struct {
	Listeners []host.Listener
	// Web is the port cyberhudweb is set to listen on, and WebLAN whether its
	// address is reachable beyond this machine.
	Web    host.Port
	WebLAN bool
	// Err is why the sockets could not be read. Listeners and Web are then
	// those of the last good reading, and empty when there was none.
	Err error
}

// Lister reads the host's listening sockets. ReadHost is the production lister.
type Lister func() ([]host.Listener, error)

// ReadHost reads the host's listening sockets.
func ReadHost() ([]host.Listener, error) { return host.Listeners() }

// Reader keeps the socket list current: a background loop reads the host off
// the render path, and rendering reads the latest. Each instance owns one.
type Reader struct {
	list     Lister
	web      func() (host.Port, bool)
	interval func() time.Duration

	mu     sync.Mutex
	latest Reading
	read   bool
	stop   chan struct{}
}

// NewReader returns a reader that reads sockets with list and the web port
// with web, and waits interval() between reads. It reads nothing until Start
// or Read.
func NewReader(list Lister, web func() (host.Port, bool), interval func() time.Duration) *Reader {
	return &Reader{list: list, web: web, interval: interval}
}

// Start takes a reading synchronously and starts the background loop.
// Idempotent.
func (r *Reader) Start() {
	r.mu.Lock()
	if r.stop != nil {
		r.mu.Unlock()
		return
	}
	stop := make(chan struct{})
	r.stop = stop
	r.mu.Unlock()

	r.Read()
	go r.loop(stop)
}

// Stop stops the background loop. Idempotent.
func (r *Reader) Stop() {
	r.mu.Lock()
	stop := r.stop
	r.stop = nil
	r.mu.Unlock()
	if stop != nil {
		close(stop)
	}
}

func (r *Reader) loop(stop <-chan struct{}) {
	for {
		timer := time.NewTimer(r.interval())
		select {
		case <-stop:
			timer.Stop()
			return
		case <-timer.C:
		}
		r.Read()
	}
}

// Read takes one reading and stores it as the latest. The host calls run
// outside the lock so rendering never waits on them.
func (r *Reader) Read() {
	listeners, err := r.list()
	web, lan := r.web()
	r.mu.Lock()
	defer r.mu.Unlock()
	if err != nil {
		r.latest = Reading{Listeners: r.latest.Listeners, Web: r.latest.Web, WebLAN: r.latest.WebLAN, Err: err}
	} else {
		r.latest = Reading{Listeners: listeners, Web: web, WebLAN: lan}
	}
	r.read = true
}

// Latest returns the latest reading, and whether there has been one.
func (r *Reader) Latest() (Reading, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.latest, r.read
}
