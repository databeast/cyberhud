package serial

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/serial/source"
)

type Policy = source.Policy
type Snapshot = source.Snapshot

// serialRegistry and registeredStyleNames live in styles.go.

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// policy is the mode's live policy; source.Keys declares it. Every change is
// handed to the monitor, which resets its buffer when the port or baud
// changed.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:      "serial",
	Default:   source.DefaultPolicy,
	Keys:      source.Keys,
	Normalize: source.RepairAutoSelect,
	OnChange:  func(_, next Policy) { source.SetPolicy(next) },
	Subcommands: map[string]func([]string) string{
		"clear": func([]string) string {
			source.Clear()
			return "OK serial cleared"
		},
	},
	ExtraUsage: " | serial clear",
})

// PolicySnapshot returns the current serial monitor policy.
func PolicySnapshot() Policy { return policy.Get() }

// SetPolicy updates the serial monitor policy.
func SetPolicy(p Policy) { policy.Set(p) }
