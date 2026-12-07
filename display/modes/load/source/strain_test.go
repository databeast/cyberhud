package source

import (
	"math"
	"testing"

	"github.com/databeast/cyberhud/runtime/host"
)

// reading builds a valid sample from the given processes.
func reading(procs ...host.Process) host.ProcessSample {
	return host.ProcessSample{OK: true, Busy: 0.5, CoreCount: 4, Processes: procs}
}

func proc(pid int, name string, cpu float64) host.Process {
	return host.Process{PID: pid, Name: name, CPU: host.Cores(cpu)}
}

func itemNames(snap Snapshot) []string {
	out := make([]string, len(snap.Items))
	for i, it := range snap.Items {
		out[i] = it.Name
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// feed folds the same reading in n times and returns the last snapshot.
func feed(s *strainTracker, n int, r host.ProcessSample) Snapshot {
	var snap Snapshot
	for i := 0; i < n; i++ {
		snap, _ = s.update(r)
	}
	return snap
}

func TestHealthyBoxListsNothing(t *testing.T) {
	var s strainTracker
	snap := feed(&s, 10, reading(proc(1, "sshd", 0.01), proc(2, "init", 0)))
	if !snap.OK || len(snap.Items) != 0 {
		t.Fatalf("idle box: got %+v, want OK and no items", snap)
	}
}

func TestEntryAndExitThresholds(t *testing.T) {
	var s strainTracker
	if snap := feed(&s, 5, reading(proc(1, "a", 0.04))); len(snap.Items) != 0 {
		t.Fatalf("below EnterAt should not list: %v", itemNames(snap))
	}
	if snap := feed(&s, 5, reading(proc(1, "a", 0.06))); !equalStrings(itemNames(snap), []string{"a"}) {
		t.Fatalf("above EnterAt should list: %v", itemNames(snap))
	}
	// Between the thresholds: stays listed, not lingering.
	snap := feed(&s, 10, reading(proc(1, "a", 0.04)))
	if len(snap.Items) != 1 || snap.Items[0].Lingering {
		t.Fatalf("between thresholds should stay listed and live: %+v", snap.Items)
	}
}

func TestLingersThenLeaves(t *testing.T) {
	var s strainTracker
	feed(&s, 5, reading(proc(1, "a", 0.5)))
	// Drop to zero: after the shown value falls under ExitBelow, the item
	// lingers for lingerReadings readings, then leaves.
	var lingered int
	for i := 0; i < 30; i++ {
		snap, _ := s.update(reading(proc(1, "a", 0)))
		if len(snap.Items) == 1 && snap.Items[0].Lingering {
			lingered++
		}
		if len(snap.Items) == 0 {
			if lingered != lingerReadings {
				t.Fatalf("lingered %d readings, want %d", lingered, lingerReadings)
			}
			return
		}
	}
	t.Fatal("item never left the list")
}

func TestOneItemPerName(t *testing.T) {
	var s strainTracker
	snap := feed(&s, 3, reading(proc(1, "chromium", 0.5), proc(2, "chromium", 0.3), proc(3, "chromium", 0.2)))
	if len(snap.Items) != 1 {
		t.Fatalf("got %d items, want 1", len(snap.Items))
	}
	it := snap.Items[0]
	if it.Count != 3 || math.Abs(it.Strains[0].Value-1.0) > 1e-9 {
		t.Fatalf("item %+v, want chromium x3 at 1.0 cores", it)
	}
}

func TestSpikeShowsButStaysLowSeverity(t *testing.T) {
	var s strainTracker
	feed(&s, 3, reading(proc(1, "a", 0)))
	snap, _ := s.update(reading(proc(1, "a", 1.0)))
	it := snap.Items[0]
	if it.Strains[0].Value < 0.5 {
		t.Fatalf("shown value %v should react to the spike", it.Strains[0].Value)
	}
	if it.Severity > 0.2 {
		t.Fatalf("severity %v should stay low for a one-reading spike", it.Severity)
	}
}

func TestSustainedRunawayReachesSevere(t *testing.T) {
	var s strainTracker
	snap := feed(&s, 40, reading(proc(1, "runaway", 1.0)))
	if sev := snap.Items[0].Severity; sev < 0.95 {
		t.Fatalf("one core sustained for 40s: severity %v, want ~1", sev)
	}
}

func TestOrderBySeverityWithHysteresis(t *testing.T) {
	var s strainTracker
	feed(&s, 40, reading(proc(1, "a", 0.50), proc(2, "b", 0.49)))
	// b edges just past a: within the margin, order holds.
	snap := feed(&s, 40, reading(proc(1, "a", 0.49), proc(2, "b", 0.50)))
	if want := []string{"a", "b"}; !equalStrings(itemNames(snap), want) {
		t.Fatalf("near-tie order %v, want %v", itemNames(snap), want)
	}
	// b clearly overtakes.
	snap = feed(&s, 40, reading(proc(1, "a", 0.2), proc(2, "b", 0.9)))
	if want := []string{"b", "a"}; !equalStrings(itemNames(snap), want) {
		t.Fatalf("clear lead order %v, want %v", itemNames(snap), want)
	}
}

func TestHistoryKeepsWindowNewestLast(t *testing.T) {
	var s strainTracker
	var snap Snapshot
	for i := 0; i < historyReadings+10; i++ {
		snap, _ = s.update(host.ProcessSample{OK: true, Busy: float64(i) / 100, CoreCount: 4})
	}
	h := snap.Machine.History
	if len(h) != historyReadings {
		t.Fatalf("history len %d, want %d", len(h), historyReadings)
	}
	if want := float64(historyReadings+9) / 100; math.Abs(h[len(h)-1]-want) > 1e-12 {
		t.Fatalf("newest point %v, want %v", h[len(h)-1], want)
	}
}

func TestHistoryNotMutatedAfterHandout(t *testing.T) {
	var s strainTracker
	first, _ := s.update(host.ProcessSample{OK: true, Busy: 0.1, CoreCount: 1})
	before := append([]float64(nil), first.Machine.History...)
	s.update(host.ProcessSample{OK: true, Busy: 0.9, CoreCount: 1})
	for i := range before {
		if first.Machine.History[i] != before[i] {
			t.Fatal("a handed-out snapshot's history changed")
		}
	}
}

func TestAlarmOnSustainedMachineLoad(t *testing.T) {
	var s strainTracker
	busy := func(b float64) host.ProcessSample { return host.ProcessSample{OK: true, Busy: b, CoreCount: 4} }
	if snap := feed(&s, 3, busy(1.0)); snap.Machine.Alarm {
		t.Fatal("a brief burst should not raise the alarm")
	}
	if snap := feed(&s, 40, busy(0.95)); !snap.Machine.Alarm {
		t.Fatalf("sustained 95%%: severity %v, want alarm", snap.Machine.Severity)
	}
	if snap := feed(&s, 40, busy(0.3)); snap.Machine.Alarm {
		t.Fatal("alarm should clear once load settles")
	}
}

func TestInvalidSampleKeepsState(t *testing.T) {
	var s strainTracker
	if _, ok := s.update(host.ProcessSample{}); ok {
		t.Fatal("invalid sample should report not ok")
	}
	feed(&s, 3, reading(proc(1, "a", 0.5)))
	if _, ok := s.update(host.ProcessSample{}); ok || len(s.order) != 1 {
		t.Fatalf("invalid sample should not disturb state, order %v", s.order)
	}
}
