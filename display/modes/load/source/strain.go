package source

import (
	"math"
	"sort"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// Smoothing time constants. Each reading moves a smoothed value
// 1-e^(-SampleInterval/tau) of the way to the new raw value.
const (
	// FastTau smooths the values shown: responsive, but not a raw flicker.
	FastTau = time.Second
	// SlowTau smooths the values that decide severity (color and order): a
	// one-second burst barely moves it, a load held for ~10s reaches it.
	SlowTau = 10 * time.Second
)

// CPU strain thresholds, in cores (1.0 = one full core), applied to the
// displayed (FastTau) value. The gap between them stops an item hovering at
// the line from blinking in and out.
const (
	EnterAt   = 0.05 // an item joins the list at this much CPU
	ExitBelow = 0.03 // and stops straining below this
)

// LingerFor is how long an item stays listed (marked Lingering) after it
// stops straining, so a brief strain is still readable and an intermittent
// one does not flicker.
const LingerFor = 5 * time.Second

// SevereAt is the sustained CPU, in cores, at which CPU severity reaches 1:
// one core kept fully busy, so a runaway single thread reads as severe.
const SevereAt = 1.0

// OvertakeMargin is the order hysteresis: an item moves above its neighbour
// only when its severity leads by more than this, so near-equal items keep
// their places instead of trading them on every reading.
const OvertakeMargin = 0.02

// HistoryWindow is how much whole-machine load history the snapshot carries
// (one point per reading), for the load sparkline.
const HistoryWindow = 60 * time.Second

// AlarmAt is the sustained whole-machine busy fraction at which the machine is
// in alarm: the load display stops being calm and draws the eye.
const AlarmAt = 0.75

// forgetBelow is the smoothed CPU, in cores, under which an unlisted name is
// no longer tracked.
const forgetBelow = 0.001

var (
	fastWeight      = weight(FastTau)
	slowWeight      = weight(SlowTau)
	lingerReadings  = int(LingerFor / SampleInterval)
	historyReadings = int(HistoryWindow / SampleInterval)
)

// weight is the EMA weight per reading for time constant tau.
func weight(tau time.Duration) float64 {
	return 1 - math.Exp(-float64(SampleInterval)/float64(tau))
}

// track is one command name's state between readings.
type track struct {
	count  int
	fast   float64 // CPU in cores, FastTau
	slow   float64 // CPU in cores, SlowTau
	listed bool
	linger int // readings left before a no-longer-straining item leaves
}

func (t track) severity() float64 { return math.Min(1, t.slow/SevereAt) }

// strainTracker turns per-interval process samples into the list of things
// straining the system: grouping by name, smoothing, entry/exit with
// lingering, and severity order with hysteresis.
type strainTracker struct {
	tracks   map[string]*track
	order    []string // listed names, display order
	busyFast float64
	busySlow float64
	history  []float64 // raw busy per reading, oldest first, at most historyReadings
	started  bool
}

// update folds one sample in and returns the snapshot to display. A sample
// without a valid interval returns ok false and leaves the state untouched.
func (s *strainTracker) update(sample host.ProcessSample) (Snapshot, bool) {
	if !sample.OK {
		return Snapshot{}, false
	}
	if s.tracks == nil {
		s.tracks = map[string]*track{}
	}

	// Group the reading by command name.
	cpu := map[string]float64{}
	count := map[string]int{}
	for _, p := range sample.Processes {
		cpu[p.Name] += float64(p.CPU)
		count[p.Name]++
	}

	// Smooth every tracked or present name; names gone from the reading
	// (all their processes exited) fold in as zero.
	for name, v := range cpu {
		if s.tracks[name] == nil {
			// First sighting: the shown value starts at the reading (the
			// smoothing step below leaves it there); the sustained value
			// starts from zero, so a new process cannot look severe before
			// it has proved sustained.
			s.tracks[name] = &track{fast: v}
		}
	}
	for name, t := range s.tracks {
		v, present := cpu[name]
		if present {
			t.count = count[name]
		}
		t.fast += fastWeight * (v - t.fast)
		t.slow += slowWeight * (v - t.slow)
		switch {
		case t.fast >= EnterAt || (t.listed && t.fast >= ExitBelow):
			t.listed, t.linger = true, lingerReadings
		case t.listed && t.linger > 0:
			t.linger--
		default:
			t.listed = false
		}
		if !t.listed && t.fast < forgetBelow && t.slow < forgetBelow {
			delete(s.tracks, name)
		}
	}

	// Machine context.
	if !s.started {
		s.busyFast, s.busySlow, s.started = sample.Busy, slowWeight*sample.Busy, true
	} else {
		s.busyFast += fastWeight * (sample.Busy - s.busyFast)
		s.busySlow += slowWeight * (sample.Busy - s.busySlow)
	}
	// A fresh slice each time: snapshots handed out earlier are never mutated.
	keep := s.history[max(0, len(s.history)-(historyReadings-1)):]
	s.history = append(append(make([]float64, 0, len(keep)+1), keep...), sample.Busy)

	s.order = s.reorder()

	items := make([]Item, 0, len(s.order))
	for _, name := range s.order {
		t := s.tracks[name]
		sev := t.severity()
		items = append(items, Item{
			Name:      name,
			Count:     t.count,
			Strains:   []Strain{{Kind: StrainCPU, Value: t.fast, Severity: sev}},
			Severity:  sev,
			Lingering: t.fast < ExitBelow,
		})
	}
	return Snapshot{
		OK: true,
		Machine: Machine{
			Busy:      s.busyFast,
			Severity:  s.busySlow,
			CoreCount: sample.CoreCount,
			History:   s.history,
			Alarm:     s.busySlow >= AlarmAt,
		},
		Items: items,
	}, true
}

// reorder returns the listed names in display order: the previous order for
// items still listed, newcomers after them by severity, then adjacent swaps
// only where the lower item's severity leads by more than OvertakeMargin.
// Each swap removes one such out-of-margin inversion and creates none, so the
// passes terminate.
func (s *strainTracker) reorder() []string {
	order := make([]string, 0, len(s.tracks))
	placed := map[string]bool{}
	for _, name := range s.order {
		if t := s.tracks[name]; t != nil && t.listed {
			order = append(order, name)
			placed[name] = true
		}
	}
	var fresh []string
	for name, t := range s.tracks {
		if t.listed && !placed[name] {
			fresh = append(fresh, name)
		}
	}
	sort.Slice(fresh, func(i, j int) bool {
		si, sj := s.tracks[fresh[i]].severity(), s.tracks[fresh[j]].severity()
		if si != sj {
			return si > sj
		}
		return fresh[i] < fresh[j]
	})
	order = append(order, fresh...)

	for swapped := true; swapped; {
		swapped = false
		for i := 0; i+1 < len(order); i++ {
			if s.tracks[order[i+1]].severity() > s.tracks[order[i]].severity()+OvertakeMargin {
				order[i], order[i+1] = order[i+1], order[i]
				swapped = true
			}
		}
	}
	return order
}
