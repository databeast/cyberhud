package schedule

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/schedule/source"
)

type Policy = source.Policy
type Snapshot = source.Snapshot

// DefaultPolicy returns the baseline schedule policy.
func DefaultPolicy() Policy { return source.DefaultPolicy() }

// policy is the mode's live policy; source.Keys declares it. Every change is
// handed to the fetcher, which refetches at once when the source changed.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:     "schedule",
	Default:  source.DefaultPolicy,
	Keys:     source.Keys,
	OnChange: func(_, next Policy) { source.SetPolicy(next) },
})

// PolicySnapshot returns the current schedule policy.
func PolicySnapshot() Policy { return policy.Get() }

// SetPolicy updates the schedule policy.
func SetPolicy(p Policy) { policy.Set(p) }
