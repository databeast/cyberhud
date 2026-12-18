package source

import (
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// Accent is the boot-in-progress color accent.
type Accent = sharedcolor.AccentName

// Accents is the accent codec: the valid accents for boot status theming.
var Accents = policykit.Enum(sharedcolor.StandardAccents...)

// Effects switches each visual effect of the boot ladder off. It stores
// opt-outs so its zero value is every effect on: a Policy literal that never
// mentions effects gets the full look. A slow panel draws none of the animated
// effects regardless. Read the switches through the methods.
type Effects struct {
	NoDecrypt  bool
	NoFade     bool
	NoSweep    bool
	NoOdometer bool
	NoBlink    bool
	NoBrackets bool
}

// Decrypt: labels resolve out of scrambled glyphs.
func (e Effects) Decrypt() bool { return !e.NoDecrypt }

// Fade: rows fade in, reached rungs recede, everything fades out at handoff.
func (e Effects) Fade() bool { return !e.NoFade }

// Sweep: scanline passes when a rung is reached and when boot completes.
func (e Effects) Sweep() bool { return !e.NoSweep }

// Odometer: the T+ counter and boot time turn on rolling digit wheels.
func (e Effects) Odometer() bool { return !e.NoOdometer }

// Blink: the active rung's marker and pip blink.
func (e Effects) Blink() bool { return !e.NoBlink }

// Brackets: the corner brackets.
func (e Effects) Brackets() bool { return !e.NoBrackets }

// AllEffects is every effect on: the default look.
func AllEffects() Effects { return Effects{} }

// EffectKey is one effect's policy key. It is the single description of an
// effect switch: options metadata, the command handler, the policy snapshot
// and the fingerprint all come from Keys, so adding an effect is one entry.
//
// Each entry carries its catalog option as a literal OptionDefinition: that is
// both the metadata clients read and what buildtools/doccheck matches against
// the documentation's Options table.
type EffectKey = policykit.Switch[Effects]

// boolAllowed is the allowed-values list of every effect switch.
var boolAllowed = []string{"true", "false"}

// EffectKeys lists every effect switch, in display order.
var EffectKeys = []EffectKey{
	{Option: catalog.OptionDefinition{Key: "decrypt", Type: "bool", Summary: "Resolve labels out of scrambled glyphs.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoDecrypt }},
	{Option: catalog.OptionDefinition{Key: "fade", Type: "bool", Summary: "Fade rows in, recede reached stages, fade out at handoff.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoFade }},
	{Option: catalog.OptionDefinition{Key: "sweep", Type: "bool", Summary: "Scanline pass when a stage is reached and when boot completes.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoSweep }},
	{Option: catalog.OptionDefinition{Key: "odometer", Type: "bool", Summary: "Roll the T+ counter and boot time on digit wheels.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoOdometer }},
	{Option: catalog.OptionDefinition{Key: "blink", Type: "bool", Summary: "Blink the active stage's marker and pip.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoBlink }},
	{Option: catalog.OptionDefinition{Key: "brackets", Type: "bool", Summary: "Corner brackets framing the panel.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoBrackets }},
}

// LookupEffect returns the effect switch named key.
func LookupEffect(key string) (EffectKey, bool) { return policykit.LookupSwitch(EffectKeys, key) }

// Policy captures all runtime-configurable parameters for the systemd mode.
type Policy struct {
	ColorAccent Accent // boot-in-progress color accent
	Effects     Effects
}

// DefaultPolicy returns the default systemd policy.
func DefaultPolicy() Policy {
	return Policy{
		ColorAccent: "amber",
		Effects:     AllEffects(),
	}
}

// Keys is the policy's declaration: the accent, then one switch per effect.
var Keys = []policykit.Key[Policy]{
	policykit.Field("color_accent", Accents, func(p *Policy) *Accent { return &p.ColorAccent }, "Boot progress accent color."),
	policykit.Switches(func(p *Policy) *Effects { return &p.Effects }, EffectKeys...),
}
