package attractkit

import (
	"fmt"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
)

// AutoStyle is the style value that lets the registry pick the best fit for
// the panel; the policy stores it as "".
const AutoStyle = "auto"

var boolAllowed = []string{"true", "false"}

// EffectKeys lists every effect switch, in display order.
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

// Policy holds every runtime-configurable parameter of a single-scene attract
// mode.
type Policy struct {
	Style   string // resolution-specific style name, "" = best fit for the panel
	Dwell   int    // seconds each run of the scene plays, MinDwell..MaxDwell
	Effects Effects
}

// Snapshot is everything a style draws from: the resolved frame of the show.
// The modes have no live data, so the frame is the whole snapshot.
type Snapshot struct {
	Frame Frame
}

// DefaultPolicy returns the default policy: every effect on.
func DefaultPolicy() Policy {
	return Policy{Dwell: DefaultDwell}
}

// Options is the policy's catalog option list.
func (p Policy) Options() []catalog.OptionDefinition {
	opts := []catalog.OptionDefinition{
		{Key: "style", Type: "string", Summary: "Visual presentation style; auto picks the best fit for the panel.", Default: "auto", Allowed: nil},
		{Key: "dwell", Type: "int", Summary: "Seconds each run of the scene plays (6-120); slow panels hold the still at least 30.", Default: "20"},
	}
	for _, k := range EffectKeys {
		opts = append(opts, k.Option)
	}
	return opts
}

// Fingerprint encodes every field, so any policy change forces a redraw.
func (p Policy) Fingerprint() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%d", p.Style, p.Dwell)
	for _, k := range EffectKeys {
		if k.Get(p.Effects) {
			b.WriteString("|1")
		} else {
			b.WriteString("|0")
		}
	}
	return b.String()
}

// ToMap is the policy as the persisted key/value map.
func (p Policy) ToMap() map[string]interface{} {
	m := map[string]interface{}{
		"style": p.Style,
		"dwell": p.Dwell,
	}
	for _, k := range EffectKeys {
		m[k.Key()] = k.Get(p.Effects)
	}
	return m
}
