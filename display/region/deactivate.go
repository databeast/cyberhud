package region

import (
	"log"
	"sync"
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
)

// deactivateWarnAfter is how long a Deactivate may run before it is logged as
// slow. It is not a timeout: the call still runs to completion.
const deactivateWarnAfter = 5 * time.Second

// modeGate tracks, per mode ID, the Deactivate calls still running, so a mode
// is not activated again while its previous instance is still releasing
// what it holds (a serial port, a GPIO line, a bus scanner) (Req 36.3).
type modeGate struct {
	mu      sync.Mutex
	pending map[string]*pendingDeactivations
}

type pendingDeactivations struct {
	n    int
	idle chan struct{} // closed when n drops to zero
}

func newModeGate() *modeGate { return &modeGate{pending: map[string]*pendingDeactivations{}} }

// begin records a Deactivate of mode and returns the function that ends it.
func (g *modeGate) begin(mode string) (end func()) {
	g.mu.Lock()
	p := g.pending[mode]
	if p == nil {
		p = &pendingDeactivations{idle: make(chan struct{})}
		g.pending[mode] = p
	}
	p.n++
	g.mu.Unlock()
	return func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		if p.n--; p.n == 0 {
			close(p.idle)
			delete(g.pending, mode)
		}
	}
}

// wait blocks until no Deactivate of mode is running.
func (g *modeGate) wait(mode string) {
	g.mu.Lock()
	p := g.pending[mode]
	g.mu.Unlock()
	if p != nil {
		<-p.idle
	}
}

// deactivate runs old.Deactivate on its own goroutine, so a slow teardown
// does not stall rendering (Req 36.1), and returns a channel closed when it
// has finished. A run longer than deactivateWarnAfter is logged. Without a
// gate (a Region outside a RegionManager) it waits for the call instead.
func (r *Region) deactivate(old modeapi.ModeInstance, mode string) <-chan struct{} {
	done := make(chan struct{})
	end := func() {}
	if r.gate != nil {
		end = r.gate.begin(mode)
	}
	name := r.name
	go func() {
		defer close(done)
		defer end()
		slow := time.AfterFunc(deactivateWarnAfter, func() {
			log.Printf("region %q: Deactivate of mode %q is taking longer than %s", name, old.ID(), deactivateWarnAfter)
		})
		defer slow.Stop()
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("region %q: Deactivate panicked for mode %q: %v", name, old.ID(), rec)
			}
		}()
		old.Deactivate()
	}()
	if r.gate == nil {
		// A bare Region (tests, the snapshot harness) has no render loop to
		// keep running and nothing to coordinate with: it waits.
		<-done
	}
	return done
}

// waitForDeactivation blocks until no earlier instance of mode is still
// deactivating.
func (r *Region) waitForDeactivation(mode string) {
	if r.gate != nil {
		r.gate.wait(mode)
	}
}
