package cpu

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/runtime/host"
)

func NormalizePolicy(p Policy) Policy { return policy.Normalize(p) }
func RegisteredStyleNames() []string  { return cpuRegistry.RegisteredNames() }

// SetSamplerForTest stops the background sampling loop (so only the test
// takes readings, and snapshot data cannot change mid-render), replaces the
// utilization sampler, and takes one reading.
func SetSamplerForTest(fn source.Sampler) {
	source.Deactivate()
	source.SetSampler(fn)
}

// AdvanceForTest takes n more readings, as n sampling intervals would.
func AdvanceForTest(n int) { source.Advance(n) }

// NewFakeSampler returns a deterministic sampler reporting a fixed spread of
// per-core loads (idle through saturated), so snapshots show the full ramp on
// any host, including non-Linux dev machines.
func NewFakeSampler() source.Sampler {
	cores := []float64{0.62, 0.18, 0.91, 0.07, 0.44, 0.33, 0.78, 0.12}
	return func(prev host.CPUState) ([]float64, host.CPUState) { return cores, prev }
}

// StoryReadings is the length of NewStorySampler's script, in readings.
var StoryReadings = len(storyCores)

// storyCores is a 4-core box's story, one reading per row: idle, a build
// starts on one core, fans out across all four into the red, finishes, and
// the box idles again.
var storyCores = [][]float64{
	{0.06, 0.04, 0.08, 0.05},
	{0.07, 0.05, 0.06, 0.04},
	{0.08, 0.06, 0.58, 0.05},
	{0.09, 0.07, 0.97, 0.06},
	{0.41, 0.36, 0.99, 0.30},
	{0.72, 0.68, 1.00, 0.64},
	{0.93, 0.90, 1.00, 0.88},
	{0.99, 0.97, 1.00, 0.98},
	{0.98, 0.99, 0.99, 0.97},
	{0.52, 0.47, 0.61, 0.44},
	{0.14, 0.11, 0.18, 0.09},
	{0.06, 0.05, 0.07, 0.04},
}

// NewStorySampler returns a sampler that plays storyCores, one row per
// reading, holding the last row once the script ends.
func NewStorySampler() source.Sampler {
	n := 0
	return func(prev host.CPUState) ([]float64, host.CPUState) {
		row := storyCores[min(n, len(storyCores)-1)]
		n++
		return row, prev
	}
}
