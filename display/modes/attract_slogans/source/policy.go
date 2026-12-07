package source

import (
	"fmt"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// AllowedPalettes lists the color schemes the slogans can be drawn in:
// sunset (gold to hot pink chrome over a pink horizon), amber and green
// (single-phosphor terminal tubes), and chrome (white to steel).
var AllowedPalettes = []string{"sunset", "amber", "green", "chrome"}

// AllowedOrders lists how the next slogan is picked: shuffled (every slogan
// once per round, in a fresh order each round) or in list order.
var AllowedOrders = []string{"shuffle", "sequential"}

// Dwell bounds, in seconds: how long a slogan is held on screen at least.
// Long slogans hold longer, so they can be read (see the animator).
const (
	MinDwell     = 2
	MaxDwell     = 60
	DefaultDwell = 6
)

// Effects switches each visual effect off; its zero value is every effect on
// (see kit.Effects). A slow panel draws none of the animated effects, and a
// 1-bit panel none of the tinted ones (glow, chroma, scanlines), regardless.
type Effects = kit.Effects

// EffectKey is one effect's policy key: its catalog option (a literal
// OptionDefinition, which clients read and buildtools/doccheck matches against
// the documentation) and the opt-out flag behind it. Options metadata, the
// command handler, the policy snapshot and the fingerprint all iterate
// EffectKeys, so adding an effect is one entry.
type EffectKey = kit.EffectKey

var boolAllowed = []string{"true", "false"}

// EffectKeys lists every effect switch, in display order.
var EffectKeys = []EffectKey{
	{Option: catalog.OptionDefinition{Key: "glitch", Type: "bool", Summary: "Tear slogans in and out and burst signal glitches while one is held.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoGlitch }},
	{Option: catalog.OptionDefinition{Key: "chroma", Type: "bool", Summary: "Colour fringes either side of the text, flaring with each glitch.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoChroma }},
	{Option: catalog.OptionDefinition{Key: "glow", Type: "bool", Summary: "Breathing phosphor halo around the text.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoGlow }},
	{Option: catalog.OptionDefinition{Key: "scanlines", Type: "bool", Summary: "CRT scanlines with a slow rolling band over the whole panel.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoScanlines }},
	{Option: catalog.OptionDefinition{Key: "crt", Type: "bool", Summary: "Let slogans arrive with the tube warming up and leave with it switching off.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoCRT }},
}

// LookupEffect returns the effect switch named key.
func LookupEffect(key string) (EffectKey, bool) { return kit.LookupEffect(EffectKeys, key) }

// AutoStyle is the style value that lets the registry pick the best fit for
// the panel; the policy stores it as "".
const AutoStyle = "auto"

// Policy holds every runtime-configurable parameter of the slogans mode.
type Policy struct {
	Style   string // resolution-specific style name, "" = best fit for the panel
	Palette string // one of AllowedPalettes
	Order   string // one of AllowedOrders
	Dwell   int    // minimum seconds a slogan is held, MinDwell..MaxDwell
	Effects Effects
}

// DefaultPolicy returns the default slogans policy: the sunset palette,
// shuffled, every effect on.
func DefaultPolicy() Policy {
	return Policy{Palette: "sunset", Order: "shuffle", Dwell: DefaultDwell}
}

// Options is the policy's catalog option list.
func (p Policy) Options() []catalog.OptionDefinition {
	opts := []catalog.OptionDefinition{
		{Key: "style", Type: "string", Summary: "Visual presentation style; auto picks the best fit for the panel.", Default: "auto", Allowed: nil},
		{Key: "palette", Type: "string", Summary: "Color scheme for the slogans and horizon.", Default: "sunset", Allowed: AllowedPalettes},
		{Key: "order", Type: "string", Summary: "Shuffle the slogans or show them in list order.", Default: "shuffle", Allowed: AllowedOrders},
		{Key: "dwell", Type: "int", Summary: "Minimum seconds each slogan is held (2-60); long slogans hold longer.", Default: "6"},
	}
	for _, k := range EffectKeys {
		opts = append(opts, k.Option)
	}
	return opts
}

// Fingerprint encodes every field, so any policy change forces a redraw.
func (p Policy) Fingerprint() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%s|%s|%d", p.Style, p.Palette, p.Order, p.Dwell)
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
		"style":   p.Style,
		"palette": p.Palette,
		"order":   p.Order,
		"dwell":   p.Dwell,
	}
	for _, k := range EffectKeys {
		m[k.Key()] = k.Get(p.Effects)
	}
	return m
}
