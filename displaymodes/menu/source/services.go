package source

import (
	"sync"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// ServicePollInterval is how often a ServiceReader asks systemd for its loaded
// services, so a service that starts, stops or fails on its own shows it, and
// one loaded or unloaded appears or goes, within a few seconds.
const ServicePollInterval = 2 * time.Second

// ServiceLister lists the loaded services and their states. host.Services is
// the production lister.
type ServiceLister func() []host.UnitStatus

// ServiceReader keeps the services page's list current: a background loop
// lists the loaded services every ServicePollInterval, off the render path,
// and rendering reads the latest. Each menu instance owns one.
type ServiceReader struct {
	list ServiceLister

	mu     sync.Mutex
	latest []host.UnitStatus
	stop   chan struct{}
	poke   chan struct{}
}

// NewServiceReader returns a reader that lists services with list. It reads
// nothing until Start.
func NewServiceReader(list ServiceLister) *ServiceReader {
	return &ServiceReader{list: list}
}

// Start takes a reading synchronously and starts the background loop.
// Idempotent.
func (r *ServiceReader) Start() {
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
func (r *ServiceReader) Stop() {
	r.mu.Lock()
	stop := r.stop
	r.stop, r.poke = nil, nil
	r.mu.Unlock()
	if stop != nil {
		close(stop)
	}
}

// Refresh asks the loop for a pass now, without waiting for it: after a
// service is started, stopped or restarted, its new state shows at once
// rather than at the next poll. It does nothing while stopped.
func (r *ServiceReader) Refresh() {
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

func (r *ServiceReader) loop(stop <-chan struct{}, poke <-chan struct{}) {
	ticker := time.NewTicker(ServicePollInterval)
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

// Read takes one reading and stores it as the latest. The systemctl call runs
// outside the lock so rendering never waits on it.
func (r *ServiceReader) Read() {
	services := r.list()
	r.mu.Lock()
	r.latest = services
	r.mu.Unlock()
}

// Services returns the latest list of loaded services, sorted by name. The
// slice is never mutated after it is stored, so callers may read it freely.
func (r *ServiceReader) Services() []host.UnitStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.latest
}
