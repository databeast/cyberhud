package attractkit

import (
	"strconv"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
)

var boolAllowed = []string{"true", "false"}

// EffectKeys lists every effect switch, in display order. Their catalog
// Default is "true", every effect on; a mode whose effects default off lists
// them through effectKeys.
var EffectKeys = []EffectKey{
	{Option: catalog.OptionDefinition{Key: "glitch", Type: "bool", Summary: "Tear the scene in and out and burst signal glitches while it plays.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoGlitch }},
	{Option: catalog.OptionDefinition{Key: "chroma", Type: "bool", Summary: "Colour fringes either side of lit shapes, flaring with each glitch.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoChroma }},
	{Option: catalog.OptionDefinition{Key: "glow", Type: "bool", Summary: "Phosphor halo around everything lit.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoGlow }},
	{Option: catalog.OptionDefinition{Key: "scanlines", Type: "bool", Summary: "CRT scanlines with a slow rolling band over the whole panel.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoScanlines }},
	{Option: catalog.OptionDefinition{Key: "crt", Type: "bool", Summary: "Let the scene arrive with the tube warming up and leave with it switching off.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoCRT }},
}

// NoEffects is every effect switched off: the default of a mode whose own look
// does not use the kit's effects unless the user turns them on.
var NoEffects = Effects{NoGlitch: true, NoChroma: true, NoGlow: true, NoScanlines: true, NoCRT: true}

// effectKeys is EffectKeys with each catalog Default read from def.
func effectKeys(def Effects) []EffectKey {
	out := make([]EffectKey, len(EffectKeys))
	for i, k := range EffectKeys {
		k.Option.Default = strconv.FormatBool(k.Get(def))
		out[i] = k
	}
	return out
}

// None is the knobs of a mode that has none of its own.
type None struct{}

// PolicyOf holds every runtime-configurable parameter of an attract mode: the
// kit's dwell and effect switches, and the mode's own knobs.
type PolicyOf[X any] struct {
	Dwell   int // seconds each run of the scene plays, MinDwell..MaxDwell
	Effects Effects
	Knobs   X
}

// Policy is the policy of a mode with no knobs of its own.
type Policy = PolicyOf[None]

// ViewOf is everything a style of a mode whose own knobs are X draws from,
// resolved by the mode for this frame: the frame of the show, the knobs and
// the effect switches. The modes have no live data, so this is the whole
// view.
type ViewOf[X any] struct {
	// Scene is the mode's scene, for StageBuild. A mode whose scene depends
	// on its knobs or on the panel's shape builds its own in its styles
	// instead.
	Scene   Scene
	Frame   Frame
	Knobs   X
	Effects Effects
}

// View is ViewOf for a mode with no knobs of its own.
type View = ViewOf[None]

// DefaultPolicy returns the default policy: every effect on.
func DefaultPolicy() Policy {
	return Policy{Dwell: DefaultDwell}
}

// dwellCodec is whole seconds from MinDwell to MaxDwell; a stored value of
// zero or less is the default (ClampDwell).
func dwellCodec() policykit.Codec[int] {
	c := policykit.Int(MinDwell, MaxDwell)
	c.Normalize = func(v, _ int) int { return ClampDwell(v) }
	return c
}

// keysOf is the policy's declaration: the mode's knobs, then dwell (a mode
// that plays in runs), then one switch per effect.
func keysOf[X any](knobs []policykit.Key[X], runs bool, def Effects) []policykit.Key[PolicyOf[X]] {
	var keys []policykit.Key[PolicyOf[X]]
	if len(knobs) > 0 {
		keys = append(keys, policykit.Nest(func(p *PolicyOf[X]) *X { return &p.Knobs }, knobs...))
	}
	if runs {
		keys = append(keys, policykit.Field("dwell", dwellCodec(), func(p *PolicyOf[X]) *int { return &p.Dwell },
			"Seconds each run of the scene plays (6-120); slow panels hold the still at least 30."))
	}
	return append(keys, policykit.Switches(func(p *PolicyOf[X]) *Effects { return &p.Effects }, effectKeys(def)...))
}

// Keys is the declaration of a mode with no knobs: dwell, then one switch per
// effect.
var Keys = keysOf[None](nil, true, Effects{})
