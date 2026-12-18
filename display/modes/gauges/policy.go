package gauges

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/gauges/source"
)

// policy is the mode's live policy; source.Keys declares it. A change bumps
// the render version. The set and get sub-commands manage the gauge payload.
var policy = policykit.New(policykit.Spec[source.Policy]{
	Verb:      "gauges",
	Default:   source.DefaultPolicy,
	Keys:      source.Keys,
	Normalize: source.RepairRange,
	OnChange:  func(_, _ source.Policy) { bumpVersion() },
	Usage:     "gauges set <payload> | gauges get | gauges [shape=<auto|linear|ring|arc|pie>] [show_labels=<true|false>] [label_tier=<auto|small|normal|large|fullsize>] [accent=<name|none>] [default_min=<float>] [default_max=<float>] [columns=<int>] [rows=<int>] [tile_gap_px=<int>] [padding_pct=<int>]",
})

// SetPolicy replaces the gauges policy, normalizing it first.
func SetPolicy(p source.Policy) { policy.Set(p) }

// PolicySnapshot returns the current gauges policy.
func PolicySnapshot() source.Policy { return policy.Get() }
