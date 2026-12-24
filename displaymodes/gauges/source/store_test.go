package source

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func mustParse(t *testing.T, payload string) []Gauge {
	t.Helper()
	gs, err := ParsePayload(payload)
	if err != nil {
		t.Fatalf("ParsePayload: %v", err)
	}
	return gs
}

func labels(s Set) string {
	var out []string
	for _, g := range s.Gauges {
		out = append(out, g.Label)
	}
	return strings.Join(out, ",")
}

func TestStoreReplaceDropsGaugesNotInTheNewSet(t *testing.T) {
	var s Store
	s.Replace(mustParse(t, `[{"label":"a","value":1},{"label":"b","value":2}]`), t0)
	s.Replace(mustParse(t, `[{"label":"b","value":3}]`), t0.Add(time.Second))
	set := s.Snapshot()
	if labels(set) != "b" {
		t.Fatalf("gauges %q, want b", labels(set))
	}
	if _, kept := set.History["a"]; kept {
		t.Fatalf("history of a dropped gauge survived")
	}
	if got := set.History["b"]; len(got) != 2 || got[1] != 3 {
		t.Fatalf("history of b %v, want its two values", got)
	}
}

// update replaces a gauge in place, adds a new one at the end and leaves the
// rest, with their old update times.
func TestStoreUpdate(t *testing.T) {
	var s Store
	s.Replace(mustParse(t, `[{"label":"a","value":1},{"label":"b","value":2}]`), t0)
	later := t0.Add(5 * time.Second)
	if err := s.Update(mustParse(t, `[{"label":"a","value":10},{"label":"c","value":30}]`), later); err != nil {
		t.Fatal(err)
	}
	set := s.Snapshot()
	if labels(set) != "a,b,c" {
		t.Fatalf("gauges %q, want a,b,c", labels(set))
	}
	if set.Gauges[0].Value != 10 || !set.Gauges[0].Updated.Equal(later) {
		t.Fatalf("a was not replaced: %+v", set.Gauges[0])
	}
	if set.Gauges[1].Value != 2 || !set.Gauges[1].Updated.Equal(t0) {
		t.Fatalf("b changed: %+v", set.Gauges[1])
	}
}

func TestStoreUpdateRefusesPastTheLimit(t *testing.T) {
	var s Store
	var parts []string
	for i := 0; i < MaxGauges; i++ {
		parts = append(parts, `{"label":"g`+strconv.Itoa(i)+`","value":1}`)
	}
	s.Replace(mustParse(t, "["+strings.Join(parts, ",")+"]"), t0)
	if err := s.Update(mustParse(t, `{"label":"one-too-many","value":1}`), t0); err == nil {
		t.Fatalf("a gauge past the limit was added")
	}
	if n := len(s.Snapshot().Gauges); n != MaxGauges {
		t.Fatalf("%d gauges after a refused update, want %d", n, MaxGauges)
	}
	// Updating one that is there is still fine.
	if err := s.Update(mustParse(t, `{"label":"g0","value":9}`), t0); err != nil {
		t.Fatal(err)
	}
}

func TestStoreHistoryIsBounded(t *testing.T) {
	var s Store
	for i := 0; i < HistoryLen+25; i++ {
		s.Replace(mustParse(t, `{"label":"a","value":`+strconv.Itoa(i)+`}`), t0)
	}
	h := s.Snapshot().History["a"]
	if len(h) != HistoryLen || h[len(h)-1] != float64(HistoryLen+24) {
		t.Fatalf("history of %d values ending %v", len(h), h[len(h)-1])
	}
}

// A snapshot is the caller's: changing it does not change the store.
func TestStoreSnapshotIsACopy(t *testing.T) {
	var s Store
	s.Replace(mustParse(t, `{"label":"a","value":1}`), t0)
	snap := s.Snapshot()
	snap.Gauges[0].Value = 99
	snap.History["a"][0] = 99
	again := s.Snapshot()
	if again.Gauges[0].Value != 1 || again.History["a"][0] != 1 {
		t.Fatalf("the store changed through a snapshot: %+v", again)
	}
}

func TestStoreClear(t *testing.T) {
	var s Store
	s.Replace(mustParse(t, `{"label":"a","value":1}`), t0)
	s.Clear()
	if set := s.Snapshot(); len(set.Gauges) != 0 || len(set.History) != 0 {
		t.Fatalf("not cleared: %+v", set)
	}
}
