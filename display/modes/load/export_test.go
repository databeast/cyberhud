package load

import (
	"math"

	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/runtime/host"
)

func NormalizePolicy(p Policy) Policy { return policy.Normalize(p) }
func RegisteredStyleNames() []string  { return loadRegistry.RegisteredNames() }

// SetSamplerForTest stops the background sampling loop (so only the test
// takes readings, and snapshot data cannot change mid-render), replaces the
// process sampler, and takes one reading.
func SetSamplerForTest(fn source.Sampler) {
	source.Deactivate()
	source.SetSampler(fn)
}

// AdvanceForTest takes n more readings, as n sampling intervals would, so
// sustained (severity) values settle without a running loop.
func AdvanceForTest(n int) { source.Advance(n) }

// StoryReadings is the length of NewStorySampler's script, in readings.
const StoryReadings = 72

// NewStorySampler returns a deterministic sampler scripting a 4-core box
// getting into trouble and out of it, one reading per call (a second of the
// box's life each):
//
//	 0-11  calm: only light processes below the strain threshold
//	12-49  trouble: python3 ramps to one full core and holds (a runaway
//	       single thread); chromium x3 and rsync join; machine load climbs to
//	       ~90% and holds long enough to raise the alarm
//	50-71  recovery: python3 and rsync exit, chromium settles; entries
//	       linger dimmed and leave, the alarm clears, the box is calm again
func NewStorySampler() source.Sampler {
	n := 0
	ramp := func(from, to int, lo, hi float64) float64 { // lo..hi across readings from..to
		t := math.Max(0, math.Min(1, float64(n-from)/float64(to-from)))
		return lo + (hi-lo)*t
	}
	return func(prev host.ProcessState) (host.ProcessSample, host.ProcessState) {
		wobble := 0.03 * math.Sin(float64(n)*0.9)
		procs := []host.Process{
			{Name: "sshd", PID: 744, CPU: 0.02},
			{Name: "nginx", PID: 610, CPU: 0.03},
			{Name: "postgres", PID: 588, CPU: 0.02},
		}
		busy := 0.14 + wobble
		switch {
		case n >= 12 && n < 50:
			procs = append(procs,
				host.Process{Name: "python3", PID: 4242, CPU: host.Cores(ramp(12, 20, 0.1, 1.0))},
				host.Process{Name: "chromium", PID: 1421, CPU: host.Cores(ramp(18, 30, 0, 0.30))},
				host.Process{Name: "chromium", PID: 1430, CPU: host.Cores(ramp(18, 30, 0, 0.18))},
				host.Process{Name: "chromium", PID: 1433, CPU: host.Cores(ramp(18, 30, 0, 0.12))},
			)
			if n >= 24 {
				procs = append(procs, host.Process{Name: "rsync", PID: 902, CPU: 0.25})
			}
			busy = ramp(12, 26, 0.14, 0.90) + wobble
		case n >= 50:
			procs = append(procs,
				// Settles to 0.02 cores in total, under source.ExitBelow.
				host.Process{Name: "chromium", PID: 1421, CPU: host.Cores(ramp(50, 54, 0.30, 0.010))},
				host.Process{Name: "chromium", PID: 1430, CPU: host.Cores(ramp(50, 54, 0.18, 0.005))},
				host.Process{Name: "chromium", PID: 1433, CPU: host.Cores(ramp(50, 54, 0.12, 0.005))},
			)
			busy = ramp(50, 54, 0.90, 0.14) + wobble
		}
		n++
		return host.ProcessSample{OK: true, Busy: busy, CoreCount: 4, Processes: procs}, prev
	}
}

// NewFakeSampler returns a deterministic sampler for a 4-core box under
// strain: a multi-process runaway (chromium, ~1.8 cores), moderate and light
// consumers, processes below the strain threshold that must not be listed,
// and a machine load that rises into alarm.
func NewFakeSampler() source.Sampler {
	procs := []host.Process{
		{Name: "chromium", PID: 1421, CPU: 0.95},
		{Name: "chromium", PID: 1430, CPU: 0.55},
		{Name: "chromium", PID: 1433, CPU: 0.30},
		{Name: "rsync", PID: 902, CPU: 0.41},
		{Name: "node", PID: 3310, CPU: 0.29},
		{Name: "postgres", PID: 588, CPU: 0.18},
		{Name: "systemd-journald", PID: 212, CPU: 0.09},
		{Name: "sshd", PID: 744, CPU: 0.03},
		{Name: "pipewire", PID: 1105, CPU: 0.01},
	}
	// Machine load climbs from ~30% to ~92% over the first 30 readings with a
	// little wobble, then holds: a box that started struggling, so the load
	// sparkline has a shape, and after a minute the sustained load is past
	// source.AlarmAt (the alarm pulse is on).
	n := 0
	return func(prev host.ProcessState) (host.ProcessSample, host.ProcessState) {
		busy := 0.30 + 0.62*math.Min(1, float64(n)/30) + 0.05*math.Sin(float64(n)*0.9)
		n++
		return host.ProcessSample{OK: true, Busy: busy, CoreCount: 4, Processes: procs}, prev
	}
}
