package gpio_control

import (
	"sync"

	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/gpio_control/source"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

type Policy = source.Policy

func DefaultPolicy() Policy { return source.DefaultPolicy() }

var state = struct {
	sync.RWMutex
	pins []gpiomgr.PinState
	mgr  *gpiomgr.Manager
}{
	pins: []gpiomgr.PinState{},
}

// policy is the mode's live policy. The substyle key's values come from the
// registry, which the source package cannot see, so the keys live here.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "gpio-control",
	Default: source.DefaultPolicy,
	Keys: []policykit.Key[Policy]{
		policykit.Field("substyle", policykit.Substyle(gpioControlRegistry.Substyles(), gpioControlRegistry.NormalizeSubstyle),
			func(p *Policy) *string { return &p.Substyle }, "Presentation; empty picks one for each region."),
		policykit.Field("font", policykit.Font(), func(p *Policy) *string { return &p.Font },
			"Font selection (auto or a registered font ID)."),
	},
})

// PolicySnapshot returns a copy of the current policy.
func PolicySnapshot() Policy { return policy.Get() }

// SetPolicy updates the current policy.
func SetPolicy(p Policy) { policy.Set(p) }
