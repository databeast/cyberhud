package source

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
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
// the documentation) and the opt-out flag behind it.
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

// Policy holds every runtime-configurable parameter of the slogans mode.
type Policy struct {
	Palette string // one of AllowedPalettes
	Order   string // one of AllowedOrders
	Dwell   int    // minimum seconds a slogan is held, MinDwell..MaxDwell
	File    SloganFile
	Effects Effects
}

// DefaultPolicy returns the default slogans policy: the sunset palette,
// shuffled, every effect on.
func DefaultPolicy() Policy {
	return Policy{Palette: "sunset", Order: "shuffle", Dwell: DefaultDwell}
}

// dwell is whole seconds from MinDwell to MaxDwell. A stored value of zero or
// less is the default; others are clamped.
func dwell() policykit.Codec[int] {
	c := policykit.Int(MinDwell, MaxDwell)
	c.Normalize = func(v, def int) int {
		if v <= 0 {
			return def
		}
		return min(max(v, MinDwell), MaxDwell)
	}
	return c
}

// sloganFile is the path of a slogan list: empty (the built-in list) or a
// readable file holding at least one slogan.
func sloganFile() policykit.Codec[SloganFile] {
	return policykit.Codec[SloganFile]{
		Type: "string",
		Parse: func(s string) (SloganFile, error) {
			f := SloganFile(strings.TrimSpace(s))
			if f == "" {
				return "", nil
			}
			if _, err := f.Load(); err != nil {
				return "", err
			}
			return f, nil
		},
		Format: func(f SloganFile) string { return string(f) },
		Encode: func(f SloganFile) any { return string(f) },
		Decode: func(a any) (SloganFile, bool) {
			s, ok := a.(string)
			return SloganFile(s), ok
		},
		Usage:     "path",
		Normalize: func(f, _ SloganFile) SloganFile { return SloganFile(strings.TrimSpace(string(f))) },
	}
}

// Keys are the slogans policy's console keys, in display order.
var Keys = []policykit.Key[Policy]{
	policykit.Field("palette", policykit.Enum(AllowedPalettes...), func(p *Policy) *string { return &p.Palette },
		"Color scheme for the slogans and horizon."),
	policykit.Field("order", policykit.Enum(AllowedOrders...), func(p *Policy) *string { return &p.Order },
		"Shuffle the slogans or show them in list order."),
	policykit.Field("dwell", dwell(), func(p *Policy) *int { return &p.Dwell },
		"Minimum seconds each slogan is held (2-60); long slogans hold longer."),
	policykit.Field("file", sloganFile(), func(p *Policy) *SloganFile { return &p.File },
		"Path to a slogan list that replaces the built-in one: one slogan per line, \\n breaks a line."),
	policykit.Switches(func(p *Policy) *Effects { return &p.Effects }, EffectKeys...),
}
