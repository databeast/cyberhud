package thermal

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/thermal/source"
)

type Policy = source.Policy
type ThermalSnapshot = source.ThermalSnapshot
type ZoneReading = source.ZoneReading
type TripPoint = source.TripPoint

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// policy is the mode's live policy: the substyle, whose values come from the
// registry, then source.SourceKeys. A console command that leaves the warning
// threshold at or above the critical one is rejected; a stored policy that
// does gets the default thresholds.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "thermal",
	Default: source.DefaultPolicy,
	Keys: append([]policykit.Key[Policy]{
		policykit.Field("substyle", policykit.Substyle(thermalRegistry.Substyles(), thermalRegistry.NormalizeSubstyle),
			func(p *Policy) *string { return &p.Substyle }, "Presentation; empty picks one for each region."),
	}, source.SourceKeys...),
	Validate:  source.ValidateThresholds,
	Normalize: source.RepairThresholds,
})

func init() {
	policy.Register("Query or set thermal display options.")
}

// GetPolicy returns the current thermal policy (thread-safe).
func GetPolicy() Policy { return policy.Get() }

// SetPolicy updates the thermal policy after normalization (thread-safe).
func SetPolicy(p Policy) { policy.Set(p) }
