package gauges

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/gauges/source"
)

// policy is the mode's live policy; source.Keys declares it. The set,
// update and get sub-commands manage the gauges, which are not policy.
var policy = policykit.New(policykit.Spec[source.Policy]{
	Verb:       "gauges",
	Default:    source.DefaultPolicy,
	Keys:       source.Keys,
	Normalize:  source.RepairRange,
	ExtraUsage: " | gauges set <payload> | gauges update <payload> | gauges get",
})

// SetPolicy replaces the gauges policy, normalizing it first.
func SetPolicy(p source.Policy) { policy.Set(p) }

// PolicySnapshot returns the current gauges policy.
func PolicySnapshot() source.Policy { return policy.Get() }
