package source

import (
	"sync"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// PollInterval is how often a Reader asks BlueZ for the adapter and its
// devices, so a device that connects, disconnects or changes charge on its
// own shows it within a couple of seconds.
const PollInterval = 2 * time.Second

// Reading is one read of the host's Bluetooth state, or why it failed.
type Reading struct {
	State host.BluetoothState
	Err   error
}

// Lister reads the host's Bluetooth state. ReadHost is the production lister.
type Lister func() Reading

// ReadHost reads the host's Bluetooth state from BlueZ.
func ReadHost() Reading {
	st, err := host.Bluetooth()
	return Reading{State: st, Err: err}
}

// Reader keeps the list current: a background loop reads the host every
// PollInterval, off the render path, and rendering reads the latest. Each
// instance owns one.
type Reader struct {
	list Lister

	mu     sync.Mutex
	latest Reading
	read   bool
	stop   chan struct{}
	poke   chan struct{}
}

// NewReader returns a reader that reads with list. It reads nothing until
// Start or Read.
func NewReader(list Lister) *Reader { return &Reader{list: list} }

// Start takes a reading synchronously and starts the background loop.
// Idempotent.
func (r *Reader) Start() {
	r.mu.Lock()
	if r.stop != nil {
		r.mu.Unlock()
		return
	}
	stop, poke := make(chan struct{}), make(chan struct{}, 1)
	r.stop, r.poke = stop, poke
	r.mu.Unlock()

	r.Read()
	go r.loop(stop, poke)
}

// Stop stops the background loop. Idempotent.
func (r *Reader) Stop() {
	r.mu.Lock()
	stop := r.stop
	r.stop, r.poke = nil, nil
	r.mu.Unlock()
	if stop != nil {
		close(stop)
	}
}

// Refresh asks the loop for a pass now, without waiting for it, so the result
// of an action shows at once rather than at the next poll. It does nothing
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

func (r *Reader) loop(stop <-chan struct{}, poke <-chan struct{}) {
	ticker := time.NewTicker(PollInterval)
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

// Read takes one reading and stores it as the latest. The BlueZ call runs
// outside the lock so rendering never waits on it.
func (r *Reader) Read() {
	reading := r.list()
	r.mu.Lock()
	r.latest, r.read = reading, true
	r.mu.Unlock()
}

// Latest returns the latest reading, and whether there has been one.
func (r *Reader) Latest() (Reading, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.latest, r.read
}
