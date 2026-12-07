package host

import (
	"math"
	"testing"

	"pgregory.net/rapid"
)

// drawCounters draws whole-second counters in a range float64 represents
// exactly, so the reference formula and the implementation agree bit-for-bit.
func drawCounters(t *rapid.T, label string) CoreCounters {
	const maxVal = 1_000_000_000_000
	f := func(name string) float64 { return float64(rapid.Int64Range(0, maxVal).Draw(t, label+"_"+name)) }
	return CoreCounters{
		User: f("user"), Nice: f("nice"), System: f("system"), Idle: f("idle"),
		IOWait: f("iowait"), IRQ: f("irq"), SoftIRQ: f("softirq"), Steal: f("steal"),
	}
}

// drawCountersAtLeast draws counters where every field is >= the matching
// field of min, as real cumulative counters are.
func drawCountersAtLeast(t *rapid.T, label string, min CoreCounters) CoreCounters {
	const maxDelta = 1_000_000_000
	f := func(name string, base float64) float64 {
		return base + float64(rapid.Int64Range(0, maxDelta).Draw(t, label+"_"+name))
	}
	return CoreCounters{
		User: f("user", min.User), Nice: f("nice", min.Nice), System: f("system", min.System),
		Idle: f("idle", min.Idle), IOWait: f("iowait", min.IOWait), IRQ: f("irq", min.IRQ),
		SoftIRQ: f("softirq", min.SoftIRQ), Steal: f("steal", min.Steal),
	}
}

// TestPropertyCoreUtilization: utilization equals
// clamp((totalDelta-idleDelta)/totalDelta, 0, 1), and 0 when no time elapsed.
func TestPropertyCoreUtilization(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		prev := drawCounters(t, "prev")
		curr := drawCountersAtLeast(t, "curr", prev)

		totalDelta := curr.Total() - prev.Total()
		want := 0.0
		if totalDelta > 0 {
			idleDelta := (curr.Idle + curr.IOWait) - (prev.Idle + prev.IOWait)
			want = math.Max(0, math.Min(1, (totalDelta-idleDelta)/totalDelta))
		}
		got := CoreUtilization(prev, curr)
		if math.Abs(got-want) > 1e-12 {
			t.Fatalf("got %v, want %v (prev=%+v curr=%+v)", got, want, prev, curr)
		}
		if got < 0 || got > 1 {
			t.Fatalf("out of range: %v", got)
		}
	})
}

func TestPropertyCoreUtilizationZeroDelta(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		c := drawCounters(t, "c")
		if got := CoreUtilization(c, c); got != 0 {
			t.Fatalf("identical readings: got %v, want 0", got)
		}
	})
}

func TestPropertyUtilizationLength(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(1, 32).Draw(t, "cores")
		prev := CPUState{PerCore: make([]CoreCounters, n)}
		curr := CPUState{PerCore: make([]CoreCounters, n)}
		for i := 0; i < n; i++ {
			prev.PerCore[i] = drawCounters(t, "prev")
			curr.PerCore[i] = drawCountersAtLeast(t, "curr", prev.PerCore[i])
		}
		if got := Utilization(prev, curr); len(got) != n {
			t.Fatalf("len %d, want %d", len(got), n)
		}
	})
}

func TestCoreUtilizationCases(t *testing.T) {
	tests := []struct {
		name       string
		prev, curr CoreCounters
		want       float64
	}{
		{
			name: "half_idle_with_iowait",
			prev: CoreCounters{User: 100, System: 50, Idle: 200, IOWait: 50},
			curr: CoreCounters{User: 200, System: 100, Idle: 400, IOWait: 100},
			want: 150.0 / 400.0,
		},
		{
			name: "mostly_busy",
			prev: CoreCounters{User: 1000, Nice: 10, System: 500, Idle: 100, IOWait: 10, IRQ: 5, SoftIRQ: 5},
			curr: CoreCounters{User: 1500, Nice: 20, System: 700, Idle: 120, IOWait: 15, IRQ: 10, SoftIRQ: 10},
			want: 720.0 / 745.0,
		},
		{
			name: "mostly_idle_with_steal",
			prev: CoreCounters{User: 10, System: 5, Idle: 900, IOWait: 80, Steal: 5},
			curr: CoreCounters{User: 15, System: 8, Idle: 1800, IOWait: 160, Steal: 7},
			want: 10.0 / 990.0,
		},
		{
			name: "fully_busy",
			prev: CoreCounters{User: 100, Idle: 500},
			curr: CoreCounters{User: 200, Idle: 500},
			want: 1,
		},
		{
			// Idle going backwards (anomaly) would compute 2.0 unclamped.
			name: "clamped_high",
			prev: CoreCounters{Idle: 100, IOWait: 100},
			curr: CoreCounters{User: 100, System: 100, Idle: 50, IOWait: 50},
			want: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := CoreUtilization(tc.prev, tc.curr); math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUtilizationNeedsComparablePrev(t *testing.T) {
	one := CPUState{PerCore: []CoreCounters{{User: 1, Idle: 1}}}
	two := CPUState{PerCore: []CoreCounters{{User: 1, Idle: 1}, {User: 2, Idle: 2}}}
	if got := Utilization(CPUState{}, one); got != nil {
		t.Errorf("empty prev: got %v, want nil", got)
	}
	if got := Utilization(two, one); got != nil {
		t.Errorf("core count changed: got %v, want nil", got)
	}
}

func TestCoreCountersTotal(t *testing.T) {
	c := CoreCounters{User: 10, Nice: 20, System: 30, Idle: 40, IOWait: 50, IRQ: 60, SoftIRQ: 70, Steal: 80}
	if got := c.Total(); got != 360 {
		t.Errorf("Total() = %v, want 360", got)
	}
}

// TestPropertyRankProcesses: output keeps every entry, sorted by descending
// CPU, and preserves entry validity.
func TestPropertyRankProcesses(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(0, 50).Draw(t, "n")
		in := make([]Process, n)
		for i := range in {
			in[i] = Process{
				Name: rapid.StringMatching(`[a-zA-Z][a-zA-Z0-9_\-]{0,19}`).Draw(t, "name"),
				PID:  rapid.IntRange(1, 1_000_000).Draw(t, "pid"),
				CPU:  Cores(rapid.Float64Range(0, 8).Draw(t, "cpu")),
			}
		}
		out := rankProcesses(in)
		if want := n; len(out) != want {
			t.Fatalf("len %d, want %d", len(out), want)
		}
		for i := 0; i+1 < len(out); i++ {
			if out[i].CPU < out[i+1].CPU {
				t.Fatalf("not descending at %d: %v < %v", i, out[i].CPU, out[i+1].CPU)
			}
		}
		for i, p := range out {
			if p.Name == "" || p.PID <= 0 || p.CPU < 0 {
				t.Fatalf("invalid entry %d: %+v", i, p)
			}
		}
	})
}

func TestLoadBetween(t *testing.T) {
	prev := ProcessState{
		TotalSeconds: 1000,
		IdleSeconds:  900,
		CoreCount:    4,
		CPUSeconds:   map[int]float64{1: 10, 2: 50, 3: 5},
		Names:        map[int]string{1: "init", 2: "busy", 3: "gone"},
	}
	curr := ProcessState{
		TotalSeconds: 1004, // 1s on 4 cores: 4 core-seconds elapsed
		IdleSeconds:  901,  // 1 of the 4 core-seconds was idle
		CoreCount:    4,
		CPUSeconds:   map[int]float64{1: 10, 2: 52, 4: 1},
		Names:        map[int]string{1: "init", 2: "busy", 4: "new"},
	}
	got := LoadBetween(prev, curr)
	if !got.OK || got.CoreCount != 4 || math.Abs(got.Busy-0.75) > 1e-12 {
		t.Fatalf("sample = %+v, want OK, 4 cores, busy 0.75", got)
	}
	want := []Process{
		{Name: "busy", PID: 2, CPU: 2}, // two full cores
		{Name: "new", PID: 4, CPU: 1},  // started mid-interval: all its time counts
		{Name: "init", PID: 1, CPU: 0}, // idle
	}
	if len(got.Processes) != len(want) {
		t.Fatalf("got %+v, want %+v", got.Processes, want)
	}
	for i := range want {
		g := got.Processes[i]
		if g.Name != want[i].Name || g.PID != want[i].PID || math.Abs(float64(g.CPU-want[i].CPU)) > 1e-12 {
			t.Errorf("entry %d: got %+v, want %+v", i, g, want[i])
		}
	}
}

func TestLoadBetweenNeedsPriorReading(t *testing.T) {
	curr := ProcessState{TotalSeconds: 10, CoreCount: 1, CPUSeconds: map[int]float64{1: 1}, Names: map[int]string{1: "a"}}
	if got := LoadBetween(ProcessState{}, curr); got.OK {
		t.Errorf("empty prev: got %+v, want not OK", got)
	}
	if got := LoadBetween(curr, curr); got.OK {
		t.Errorf("no time elapsed: got %+v, want not OK", got)
	}
}
