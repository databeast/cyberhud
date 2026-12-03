package cpu

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/runtime/host"
)

func NormalizePolicy(p Policy) Policy { return normalizePolicy(p) }
func RegisteredStyleNames() []string  { return cpuRegistry.RegisteredNames() }

// SetSamplerForTest replaces the utilization sampler.
func SetSamplerForTest(fn source.Sampler) { source.SetSampler(fn) }

// NewFakeSampler returns a deterministic sampler reporting a fixed spread of
// per-core loads (idle through saturated), so snapshots show the full ramp on
// any host, including non-Linux dev machines.
func NewFakeSampler() source.Sampler {
	cores := []float64{0.62, 0.18, 0.91, 0.07, 0.44, 0.33, 0.78, 0.12}
	return func(prev host.CPUState) ([]float64, host.CPUState) { return cores, prev }
}
