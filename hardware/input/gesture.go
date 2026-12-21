package input

import (
	"cmp"
	"slices"
	"sync"
	"time"
)

// Kind is a recognised pattern on one input.
type Kind string

// The gestures the recognizer reports.
const (
	Press       Kind = "press"
	LongPress   Kind = "long"
	DoublePress Kind = "double"
)

// Kinds lists every gesture kind, in the order a client presents them.
func Kinds() []Kind { return []Kind{Press, LongPress, DoublePress} }

// Valid reports whether k is a known gesture kind.
func (k Kind) Valid() bool { return slices.Contains(Kinds(), k) }

// Gesture is one recognised gesture on one input.
type Gesture struct {
	Input ID
	Kind  Kind
}

// Timing is the recognizer's thresholds.
type Timing struct {
	// Long is how long an input must be held to be a LongPress.
	Long time.Duration
	// Double is how soon after the first release a second press must come
	// to be a DoublePress.
	Double time.Duration
}

// The default thresholds.
const (
	DefaultLong   = 600 * time.Millisecond
	DefaultDouble = 300 * time.Millisecond
)

// Normal is t with each unset or negative threshold at its default.
func (t Timing) Normal() Timing {
	if t.Long <= 0 {
		t.Long = DefaultLong
	}
	if t.Double <= 0 {
		t.Double = DefaultDouble
	}
	return t
}

// Armed is, for each input, the gesture kinds that are bound on it. The
// recognizer only waits to tell gestures apart where more than one is bound,
// so an input with only Press bound reports it on the down edge.
type Armed map[ID][]Kind

// kindSet is the gestures bound on one input.
type kindSet struct{ press, long, double bool }

func (s kindSet) any() bool       { return s.press || s.long || s.double }
func (s kindSet) pressOnly() bool { return s.press && !s.long && !s.double }

// keyState is one input's progress through a gesture.
type keyState struct {
	down bool
	// longDue is when a held input becomes a LongPress; zero when no long
	// press is pending.
	longDue time.Time
	// longFired is set once a LongPress was reported for the current hold,
	// so its release reports nothing.
	longFired bool
	// doubleDue is when a released input, waiting for a second press,
	// becomes a single Press; zero when nothing is waiting.
	doubleDue time.Time
	// swallowUp is set after a DoublePress, so the second release reports
	// nothing.
	swallowUp bool
}

// Recognizer turns edges into gestures. The state machine (Edge, Expire) is
// safe to drive directly; Start runs it from a Poller's edges and its own
// deadlines.
type Recognizer struct {
	mu     sync.Mutex
	timing Timing
	armed  map[ID]kindSet
	state  map[ID]*keyState

	out      chan Gesture
	stopCh   chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
	// rearm wakes the run loop after Arm, so a changed deadline is seen.
	rearm chan struct{}
	now   func() time.Time
}

// NewRecognizer returns a recognizer with timing, armed with nothing.
func NewRecognizer(timing Timing) *Recognizer {
	return &Recognizer{
		timing: timing.Normal(),
		armed:  map[ID]kindSet{},
		state:  map[ID]*keyState{},
		out:    make(chan Gesture, 32),
		stopCh: make(chan struct{}),
		rearm:  make(chan struct{}, 1),
		now:    time.Now,
	}
}

// Arm replaces the bound gestures and drops every gesture in progress.
func (r *Recognizer) Arm(a Armed) {
	armed := make(map[ID]kindSet, len(a))
	for id, kinds := range a {
		var s kindSet
		for _, k := range kinds {
			switch k {
			case Press:
				s.press = true
			case LongPress:
				s.long = true
			case DoublePress:
				s.double = true
			}
		}
		if s.any() {
			armed[id.Normal()] = s
		}
	}
	r.mu.Lock()
	r.armed = armed
	r.state = map[ID]*keyState{}
	r.mu.Unlock()
	select {
	case r.rearm <- struct{}{}:
	default:
	}
}

// Timing is the recognizer's thresholds.
func (r *Recognizer) Timing() Timing {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.timing
}

// SetTiming changes the thresholds from the next gesture on.
func (r *Recognizer) SetTiming(t Timing) {
	r.mu.Lock()
	r.timing = t.Normal()
	r.mu.Unlock()
}

// Edge applies one edge and returns the gestures it completes.
func (r *Recognizer) Edge(e Edge) []Gesture {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := e.Input.Normal()
	bound, ok := r.armed[id]
	if !ok {
		return nil
	}
	st := r.state[id]
	if st == nil {
		st = &keyState{}
		r.state[id] = st
	}
	if e.Down {
		return r.down(id, bound, st, e.At)
	}
	return r.up(id, bound, st, e.At)
}

func (r *Recognizer) down(id ID, bound kindSet, st *keyState, at time.Time) []Gesture {
	if st.down {
		return nil
	}
	st.down = true
	st.longFired = false
	if !st.doubleDue.IsZero() {
		// A second press inside the window.
		st.doubleDue = time.Time{}
		st.swallowUp = true
		return []Gesture{{Input: id, Kind: DoublePress}}
	}
	if bound.pressOnly() {
		// Nothing else to tell apart: report at once.
		st.swallowUp = true
		return []Gesture{{Input: id, Kind: Press}}
	}
	if bound.long {
		st.longDue = at.Add(r.timing.Long)
	}
	return nil
}

func (r *Recognizer) up(id ID, bound kindSet, st *keyState, at time.Time) []Gesture {
	if !st.down {
		return nil
	}
	st.down = false
	st.longDue = time.Time{}
	if st.swallowUp || st.longFired {
		st.swallowUp, st.longFired = false, false
		return nil
	}
	if bound.double {
		st.doubleDue = at.Add(r.timing.Double)
		return nil
	}
	if bound.press {
		return []Gesture{{Input: id, Kind: Press}}
	}
	return nil
}

// Expire reports the gestures whose deadline is at or before now: a held
// input becoming a LongPress, or a lone press whose double-press window
// closed becoming a Press.
func (r *Recognizer) Expire(now time.Time) []Gesture {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Gesture
	for id, st := range r.state {
		bound := r.armed[id]
		if st.down && !st.longDue.IsZero() && !now.Before(st.longDue) {
			st.longDue = time.Time{}
			st.longFired = true
			out = append(out, Gesture{Input: id, Kind: LongPress})
		}
		if !st.doubleDue.IsZero() && !now.Before(st.doubleDue) {
			st.doubleDue = time.Time{}
			if bound.press {
				out = append(out, Gesture{Input: id, Kind: Press})
			}
		}
	}
	// Map order is random; report in input order so a pass is deterministic.
	slices.SortFunc(out, func(a, b Gesture) int { return cmp.Compare(a.Input, b.Input) })
	return out
}

// NextDeadline is the earliest pending deadline, if any.
func (r *Recognizer) NextDeadline() (time.Time, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var next time.Time
	for _, st := range r.state {
		for _, d := range []time.Time{st.longDue, st.doubleDue} {
			if !d.IsZero() && (next.IsZero() || d.Before(next)) {
				next = d
			}
		}
	}
	return next, !next.IsZero()
}

// Gestures is the channel Start reports gestures on. It is closed when the
// run loop ends.
func (r *Recognizer) Gestures() <-chan Gesture { return r.out }

// Start runs the recognizer from edges in the background, until Stop or
// until edges is closed.
func (r *Recognizer) Start(edges <-chan Edge) {
	r.wg.Add(1)
	go r.run(edges)
}

// Stop ends the run loop and waits for it. It may be called more than once.
func (r *Recognizer) Stop() {
	r.stopOnce.Do(func() { close(r.stopCh) })
	r.wg.Wait()
}

func (r *Recognizer) run(edges <-chan Edge) {
	defer r.wg.Done()
	defer close(r.out)
	var timer *time.Timer
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for {
		var fire <-chan time.Time
		if due, ok := r.NextDeadline(); ok {
			d := due.Sub(r.now())
			if timer == nil {
				timer = time.NewTimer(d)
			} else {
				timer.Reset(d)
			}
			fire = timer.C
		}
		select {
		case <-r.stopCh:
			return
		case <-r.rearm:
		case e, ok := <-edges:
			if !ok {
				return
			}
			r.emit(r.Edge(e))
		case <-fire:
			r.emit(r.Expire(r.now()))
		}
		if timer != nil && !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
	}
}

// emit sends gestures, dropping one when the consumer is behind.
func (r *Recognizer) emit(gs []Gesture) {
	for _, g := range gs {
		select {
		case r.out <- g:
		default:
		}
	}
}
