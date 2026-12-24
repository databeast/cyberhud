package gpio

import (
	"strings"
	"time"
)

// SampleInterval is how often the sampler reads every pin: 50 times a second.
const SampleInterval = 20 * time.Millisecond

// ActivityWindow is how far back the sampler looks to tell a cycling pin from
// a steady one: two or more level changes within it make a pin Cycling, and a
// whole window without one makes it Steady again.
const ActivityWindow = 2 * time.Second

// MaxMeasuredRate is the fastest cycling the sampler reports a rate for. At
// SampleInterval it sees every edge of a square wave up to half its sample
// rate, but a rate above a fifth of it is too coarse to state.
const MaxMeasuredRate Hertz = 10

// Start runs the sampler: every SampleInterval it reads each pin's function
// and level from the hardware, whoever configured the pin, and tracks how the
// level moves. Without it, Snapshot holds what the pins were doing when the
// manager was created and what cyberhud itself set since. Start on a running
// sampler does nothing.
func (m *Manager) Start() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stop != nil {
		return
	}
	m.stop, m.done = make(chan struct{}), make(chan struct{})
	go m.run(m.stop, m.done)
}

// Stop ends the sampler and waits for it. Stop on a stopped sampler does
// nothing.
func (m *Manager) Stop() {
	m.mu.Lock()
	stop, done := m.stop, m.done
	m.stop, m.done = nil, nil
	m.mu.Unlock()
	if stop == nil {
		return
	}
	close(stop)
	<-done
}

func (m *Manager) run(stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	t := time.NewTicker(SampleInterval)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case now := <-t.C:
			m.sampleAll(now)
		}
	}
}

// OwnerInterval is how often the sampler asks the kernel who holds each line.
const OwnerInterval = time.Second

// sampleAll takes one sample of every pin at now, and every OwnerInterval
// asks the kernel who holds the user's pins.
func (m *Manager) sampleAll(now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.pins {
		p.sample(now)
	}
	for _, p := range m.panel {
		p.sample(now)
	}
	if now.Sub(m.ownersAt) >= OwnerInterval {
		m.ownersAt = now
		k := headerKernel()
		for _, p := range m.pins {
			p.checkOwner(k, now)
		}
	}
}

// checkOwner decides what else, if anything, controls the pin at now: a
// kernel consumer holding its line (a program, or a driver such as
// gpio-leds), named by the kernel; else, until foreignUntil, ExternalOwner,
// for a pin the sampler saw change that cyberhud did not change; else
// nothing. A line cyberhud holds is cyberhud's.
func (mp *managedPin) checkOwner(k kernelChip, now time.Time) {
	owner := ""
	if !mp.held {
		if k != nil {
			if li, ok := k.info(mp.state.Number); ok && li.used {
				owner = li.consumer
				if owner == "" {
					owner = "kernel"
				}
				if mp.state.Mode == ModeInput {
					mp.state.Pull = li.pull
				}
			}
		}
		if owner == "" && now.Before(mp.foreignUntil) {
			owner = ExternalOwner
		}
	}
	mp.state.Owner = owner
}

// sample reads the pin's function and level at now and updates its state. A
// pin the host cannot read (no driver, as on a development machine) keeps the
// state it has.
func (mp *managedPin) sample(now time.Time) {
	if mp.reader == nil {
		return // not readable without disturbing it; see pinReader
	}
	level, fn, selected := mp.reader.read()
	prevMode := mp.state.Mode
	changed := mp.sampled && level != mp.state.Level
	if changed {
		mp.edges = append(mp.edges, now)
		mp.active = true
	}
	mp.state.Level = level
	mp.sampled = true
	mp.record(bool(level))
	mp.state.Func = fn
	mp.state.Mode = mp.modeOf(fn, selected)
	mp.classify(now)

	// Something other than cyberhud is driving the pin when an output it does
	// not hold changes level, or the pin's function changes without cyberhud
	// changing it. An input changing level is its signal, not a driver, and
	// an input turning idle or in use is the sampler's own view of it.
	if !mp.held && mp.sampled {
		moved := changed && mp.state.Mode == ModeOutput
		switched := prevMode != mp.state.Mode && !(inputish(prevMode) && inputish(mp.state.Mode))
		if moved || switched {
			mp.foreignUntil = now.Add(ActivityWindow)
		}
	}
}

// inputish reports a mode an untouched pin moves between by itself: idle, or
// an input in use.
func inputish(m PinMode) bool { return m == ModeUnknown || m == ModeInput }

// modeOf is the mode the pin's function means. An input is in use when its
// function was selected on purpose (an RP1 pin set to GPIO; unused ones have
// none), when cyberhud configured it, or once its level has moved: a BCM283x
// pin is an input from power-up, so one that never moved is idle. An
// alternate function that is no known bus is idle too, as far as a view can
// tell.
func (mp *managedPin) modeOf(fn string, selected bool) PinMode {
	upper := strings.ToUpper(fn)
	switch {
	case busFamily(fn) != "":
		return ModeAlt
	case strings.HasPrefix(upper, "OUT"):
		return ModeOutput
	case strings.HasPrefix(upper, "IN"):
		if selected || mp.configured || mp.active {
			return ModeInput
		}
		return ModeUnknown
	default:
		return ModeUnknown
	}
}

// historyLen is how many samples one activity window holds.
const historyLen = int(ActivityWindow / SampleInterval)

// record adds one sample's level to the pin's history and updates its share
// HIGH over the samples held, so the share is meaningful from the first
// sample on and covers the whole window once it has filled.
func (mp *managedPin) record(high bool) {
	if len(mp.history) < historyLen {
		mp.history = append(mp.history, high)
	} else {
		if mp.history[mp.next] {
			mp.highs--
		}
		mp.history[mp.next] = high
		mp.next = (mp.next + 1) % historyLen
	}
	if high {
		mp.highs++
	}
	mp.state.HighShare = Share(float64(mp.highs) / float64(len(mp.history)))
}

// classify drops the edges older than the window and decides the pin's
// activity from the rest: two or more is Cycling, at the rate they make, none
// is Steady, and a single edge keeps what the pin was, so one press does not
// make a button cycle and one late edge does not end a blink.
func (mp *managedPin) classify(now time.Time) {
	cut := 0
	for cut < len(mp.edges) && now.Sub(mp.edges[cut]) > ActivityWindow {
		cut++
	}
	mp.edges = mp.edges[cut:]

	if mp.state.Mode == ModeAlt {
		mp.state.Activity, mp.state.Rate = Steady, 0
		return
	}
	switch n := len(mp.edges); {
	case n >= 2:
		// n edges span n-1 half cycles, so the rate is right from the
		// second edge on rather than climbing as the window fills.
		span := mp.edges[n-1].Sub(mp.edges[0]).Seconds()
		mp.state.Activity = Cycling
		mp.state.Rate = Hertz(float64(n-1) / 2 / span)
	case n == 0:
		mp.state.Activity, mp.state.Rate = Steady, 0
	}
}
