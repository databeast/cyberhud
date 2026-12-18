package launch

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/launch/source"
)

type Policy = source.Policy
type Snapshot = source.Snapshot

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// policy is the mode's live policy; source.Keys declares it. Every change is
// handed to the launcher, which restarts the process when the command changed.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:     "launch",
	Default:  source.DefaultPolicy,
	Keys:     source.Keys,
	OnChange: func(_, next Policy) { source.SetPolicy(next) },
	Subcommands: map[string]func([]string) string{
		"clear": func([]string) string {
			source.Clear()
			return "OK launch cleared"
		},
	},
	ExtraUsage: " | launch clear",
})

// PolicySnapshot returns the current launch policy.
func PolicySnapshot() Policy { return policy.Get() }

// SetPolicy updates the launch policy. Changing the command restarts the
// process when the mode is active.
func SetPolicy(p Policy) { policy.Set(p) }
