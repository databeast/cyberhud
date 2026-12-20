package input

import (
	"sync"
	"time"

	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
)

// PinSource finds a GPIO input by name.
type PinSource interface {
	PinIn(name string) (gpio.PinIn, bool)
}

// HostPins is the host's GPIO registry as a PinSource. periph's host drivers
// must be initialised first.
type HostPins struct{}

// PinIn implements PinSource.
func (HostPins) PinIn(name string) (gpio.PinIn, bool) {
	p := gpioreg.ByName(name)
	if p == nil {
		return nil, false
	}
	return p, true
}

// Edge is one debounced change of an input: pressed (Down) or released.
type Edge struct {
	Input ID
	Down  bool
	At    time.Time
}

// DefaultDebounce is the sampling interval when none is given.
const DefaultDebounce = 20 * time.Millisecond

// Poller samples a panel's inputs at a fixed interval, which debounces them,
// and reports each change as an Edge.
type Poller struct {
	pins     []polledPin
	interval time.Duration
	edges    chan Edge
	stopCh   chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
	now      func() time.Time
}

type polledPin struct {
	id         ID
	pin        gpio.PinIn
	activeHigh bool
	down       bool
}

// NewPoller configures the inputs' pins found in src and returns the poller,
// with the inputs whose pin src does not have. A pin that cannot be
// configured as an input is an error. A non-positive interval is
// DefaultDebounce.
func NewPoller(inputs []Input, src PinSource, interval time.Duration) (*Poller, []Input, error) {
	if interval <= 0 {
		interval = DefaultDebounce
	}
	p := &Poller{
		interval: interval,
		edges:    make(chan Edge, 32),
		stopCh:   make(chan struct{}),
		now:      time.Now,
	}
	var missing []Input
	for _, in := range Normalize(inputs) {
		pin, ok := src.PinIn(in.Pin)
		if !ok {
			missing = append(missing, in)
			continue
		}
		pull := gpio.PullUp
		if in.ActiveHigh {
			pull = gpio.PullDown
		}
		if err := pin.In(pull, gpio.NoEdge); err != nil {
			return nil, nil, err
		}
		p.pins = append(p.pins, polledPin{id: in.ID, pin: pin, activeHigh: in.ActiveHigh})
	}
	return p, missing, nil
}

// Len is the number of inputs the poller reads.
func (p *Poller) Len() int { return len(p.pins) }

// Edges is the channel the poller reports changes on. It is closed by Stop.
func (p *Poller) Edges() <-chan Edge { return p.edges }

// Start begins sampling in the background.
func (p *Poller) Start() {
	p.wg.Add(1)
	go p.run()
}

// Stop ends sampling and closes the edges channel. It may be called more
// than once.
func (p *Poller) Stop() {
	p.stopOnce.Do(func() {
		close(p.stopCh)
		p.wg.Wait()
		close(p.edges)
	})
}

func (p *Poller) run() {
	defer p.wg.Done()
	t := time.NewTicker(p.interval)
	defer t.Stop()
	for {
		select {
		case <-p.stopCh:
			return
		case <-t.C:
			p.sample()
		}
	}
}

// sample reads every pin once and reports each that changed. An edge is
// dropped when the consumer is behind, rather than blocking the sampler.
func (p *Poller) sample() {
	for i := range p.pins {
		pp := &p.pins[i]
		down := (pp.pin.Read() == gpio.High) == pp.activeHigh
		if down == pp.down {
			continue
		}
		pp.down = down
		select {
		case p.edges <- Edge{Input: pp.id, Down: down, At: p.now()}:
		default:
		}
	}
}
