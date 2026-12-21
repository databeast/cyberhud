package source

import (
	"fmt"
	"sync"
	"time"
)

// HistoryLen is how many recent values of each gauge the store keeps, for the
// sparkline type.
const HistoryLen = 60

// Store holds the gauges the user has pushed and each one's recent values.
// It is safe for concurrent use: the console pushes while the renderer reads.
type Store struct {
	mu      sync.RWMutex
	gauges  []Gauge
	history map[string][]float64
}

// Replace makes gauges the whole set, all of them updated at now. History
// is kept for a gauge whose label is still present and dropped for the rest.
func (s *Store) Replace(gauges []Gauge, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := make(map[string][]float64, len(gauges))
	out := make([]Gauge, len(gauges))
	for i, g := range gauges {
		g.Updated = now
		out[i] = g
		next[g.Label] = pushed(s.history[g.Label], g.Value)
	}
	s.gauges, s.history = out, next
}

// Update puts each of gauges in the set at now: one with a label already in
// the set replaces that gauge where it stands, any other is added at the end.
// It fails, changing nothing, when the set would pass MaxGauges.
func (s *Store) Update(gauges []Gauge, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	slot := make(map[string]int, len(s.gauges)+len(gauges))
	for i, g := range s.gauges {
		slot[g.Label] = i
	}
	added := 0
	for _, g := range gauges {
		if _, ok := slot[g.Label]; !ok {
			slot[g.Label] = len(s.gauges) + added
			added++
		}
	}
	if len(s.gauges)+added > MaxGauges {
		return fmt.Errorf("%d gauges is more than the limit of %d", len(s.gauges)+added, MaxGauges)
	}

	if s.history == nil {
		s.history = map[string][]float64{}
	}
	for _, g := range gauges {
		g.Updated = now
		if i := slot[g.Label]; i < len(s.gauges) {
			s.gauges[i] = g
		} else {
			s.gauges = append(s.gauges, g)
		}
		s.history[g.Label] = pushed(s.history[g.Label], g.Value)
	}
	return nil
}

// Clear removes every gauge.
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gauges, s.history = nil, nil
}

// Snapshot is a copy of the set, which the caller may keep.
func (s *Store) Snapshot() Set {
	s.mu.RLock()
	defer s.mu.RUnlock()
	set := Set{
		Gauges:  append([]Gauge(nil), s.gauges...),
		History: make(map[string][]float64, len(s.history)),
	}
	for label, h := range s.history {
		set.History[label] = append([]float64(nil), h...)
	}
	return set
}

// pushed is history with v added at the end, kept to HistoryLen values.
func pushed(history []float64, v float64) []float64 {
	history = append(history, v)
	if len(history) > HistoryLen {
		history = history[len(history)-HistoryLen:]
	}
	return history
}
