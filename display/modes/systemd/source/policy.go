package source

import (
	"fmt"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
)

// AllowedAccents lists the valid color accent values for boot status theming.
var AllowedAccents = []string{"cyan", "green", "amber", "red", "white", "none"}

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
	NoGrid     bool
	NoShimmer  bool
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

// Grid: the drifting grid backdrop.
func (e Effects) Grid() bool { return !e.NoGrid }

// Shimmer: the twinkling noise backdrop.
func (e Effects) Shimmer() bool { return !e.NoShimmer }

// Brackets: the corner brackets.
func (e Effects) Brackets() bool { return !e.NoBrackets }

// AllEffects is every effect on: the default look.
func AllEffects() Effects { return Effects{} }

// EffectKey is one effect's policy key. It is the single description of an
// effect switch: options metadata, the command handler, the policy snapshot
// and the fingerprint all iterate EffectKeys, so adding an effect is one entry.
//
// Each entry carries its catalog option as a literal OptionDefinition: that is
// both the metadata clients read and what buildtools/doccheck matches against
// the documentation's Options table.
type EffectKey struct {
	Option catalog.OptionDefinition
	off    func(*Effects) *bool // the opt-out flag behind the key
}

// Key is the effect's policy key, e.g. "decrypt".
func (k EffectKey) Key() string { return k.Option.Key }

// Get reports whether this effect is on in e.
func (k EffectKey) Get(e Effects) bool { return !*k.off(&e) }

// Set turns this effect on or off in e.
func (k EffectKey) Set(e *Effects, on bool) { *k.off(e) = !on }

// boolAllowed is the allowed-values list of every effect switch.
var boolAllowed = []string{"true", "false"}

// EffectKeys lists every effect switch, in display order.
var EffectKeys = []EffectKey{
	{catalog.OptionDefinition{Key: "decrypt", Type: "bool", Summary: "Resolve labels out of scrambled glyphs.", Default: "true", Allowed: boolAllowed},
		func(e *Effects) *bool { return &e.NoDecrypt }},
	{catalog.OptionDefinition{Key: "fade", Type: "bool", Summary: "Fade rows in, recede reached stages, fade out at handoff.", Default: "true", Allowed: boolAllowed},
		func(e *Effects) *bool { return &e.NoFade }},
	{catalog.OptionDefinition{Key: "sweep", Type: "bool", Summary: "Scanline pass when a stage is reached and when boot completes.", Default: "true", Allowed: boolAllowed},
		func(e *Effects) *bool { return &e.NoSweep }},
	{catalog.OptionDefinition{Key: "odometer", Type: "bool", Summary: "Roll the T+ counter and boot time on digit wheels.", Default: "true", Allowed: boolAllowed},
		func(e *Effects) *bool { return &e.NoOdometer }},
	{catalog.OptionDefinition{Key: "blink", Type: "bool", Summary: "Blink the active stage's marker and pip.", Default: "true", Allowed: boolAllowed},
		func(e *Effects) *bool { return &e.NoBlink }},
	{catalog.OptionDefinition{Key: "grid", Type: "bool", Summary: "Drifting grid backdrop.", Default: "true", Allowed: boolAllowed},
		func(e *Effects) *bool { return &e.NoGrid }},
	{catalog.OptionDefinition{Key: "shimmer", Type: "bool", Summary: "Twinkling noise backdrop.", Default: "true", Allowed: boolAllowed},
		func(e *Effects) *bool { return &e.NoShimmer }},
	{catalog.OptionDefinition{Key: "brackets", Type: "bool", Summary: "Corner brackets framing the panel.", Default: "true", Allowed: boolAllowed},
		func(e *Effects) *bool { return &e.NoBrackets }},
}

// LookupEffect returns the effect switch named key.
func LookupEffect(key string) (EffectKey, bool) {
	for _, k := range EffectKeys {
		if k.Key() == key {
			return k, true
		}
	}
	return EffectKey{}, false
}

// Policy captures all runtime-configurable parameters for the systemd mode.
type Policy struct {
	Style       string // Resolution-specific style name (e.g., "color-fast-240x240", "mono-fast-128x64")
	ColorAccent string // Boot-in-progress color accent: "cyan", "green", "amber", "red", "white", "none"
	Effects     Effects
}

// DefaultPolicy returns the default systemd policy.
func DefaultPolicy() Policy {
	return Policy{
		Style:       "",
		ColorAccent: "amber",
		Effects:     AllEffects(),
	}
}

func (p Policy) Options() []catalog.OptionDefinition {
	opts := []catalog.OptionDefinition{
		{Key: "style", Type: "string", Summary: "Visual presentation style.", Default: "", Allowed: nil},
		{Key: "color_accent", Type: "string", Summary: "Boot progress accent color.", Default: "amber", Allowed: AllowedAccents},
	}
	for _, k := range EffectKeys {
		opts = append(opts, k.Option)
	}
	return opts
}

func (p Policy) Fingerprint() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%s", p.Style, p.ColorAccent)
	for _, k := range EffectKeys {
		if k.Get(p.Effects) {
			b.WriteString("|1")
		} else {
			b.WriteString("|0")
		}
	}
	return b.String()
}

func (p Policy) ToMap() map[string]interface{} {
	m := map[string]interface{}{
		"style":        p.Style,
		"color_accent": p.ColorAccent,
	}
	for _, k := range EffectKeys {
		m[k.Key()] = k.Get(p.Effects)
	}
	return m
}
