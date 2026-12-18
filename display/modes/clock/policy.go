package clock

import (
	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/clock/source"
)

type Policy = source.Policy

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// policy is the mode's live policy: the substyle, whose values come from the
// registry, then source.SourceKeys.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "clock",
	Default: source.DefaultPolicy,
	Keys: append([]policykit.Key[Policy]{
		policykit.Field("substyle", policykit.Substyle(clockRegistry.Substyles(), clockRegistry.NormalizeSubstyle),
			func(p *Policy) *string { return &p.Substyle }, "Presentation of the time; empty picks one for each region."),
	}, source.SourceKeys...),
})

// GetPolicy returns the current clock policy (thread-safe).
func GetPolicy() source.Policy { return policy.Get() }

// SetPolicy updates the clock policy after normalization (thread-safe). A
// value outside its allowed set becomes the default.
func SetPolicy(p source.Policy) { policy.Set(p) }

// borderDefault is the clock's border frame: rounded, in the clock's
// foreground color, and on by default on mono panels, where the frame gives
// the sparse time display a defined edge.
func borderDefault(p decorations.Panel) decorations.Values {
	v := decorations.Values{
		border.KeyTheme: "rounded",
		border.KeyColor: string(decorations.Accent),
	}
	if p.Mono {
		v[border.KeyEnabled] = "true"
	}
	return v
}

func init() {
	border.Decoration.RegisterModeDefault("clock", borderDefault)
}
