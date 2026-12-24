package source

import (
	"errors"
	"strings"

	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// Policy captures all runtime-configurable parameters for the waveform attract mode.
type Policy struct {
	Speed       float64 // animation rate multiplier, [0.1, 10.0], default 1.0
	Density     float64 // number of waveform cycles across the panel (maps [0.1,1.0] → [1.5,5.5] cycles), default 0.5
	Amplitude   float64 // fraction of half panel height for trace amplitude, [0.1, 1.0], default 0.8
	Traces      int     // number of simultaneous waveform traces, [1, 8], default 3
	Persistence float64 // phosphor trail length: 0.1 a short comet, 1.0 a long ghost, default 0.5
	Direction   string  // trace direction: "horizontal" or "vertical", default "auto" (picks based on aspect ratio)
}

// DefaultPolicy returns the default waveform policy with all fields initialized
// to valid values that do not trigger normalization.
func DefaultPolicy() Policy {
	return Policy{
		Speed:       1.0,
		Density:     0.5,
		Amplitude:   0.8,
		Traces:      3,
		Persistence: 0.5,
		Direction:   "auto",
	}
}

// canonicalDirection maps a direction or its h/v short form onto auto,
// horizontal or vertical.
func canonicalDirection(s string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "horizontal", "h":
		return "horizontal", true
	case "vertical", "v":
		return "vertical", true
	case "auto":
		return "auto", true
	}
	return "", false
}

// direction is the trace direction. The console also accepts h and v; a
// stored value outside the set is auto.
func direction() policykit.Codec[string] {
	c := policykit.String(nil)
	c.Parse = func(s string) (string, error) {
		if d, ok := canonicalDirection(s); ok {
			return d, nil
		}
		return "", errors.New("must be one of [auto, h, horizontal, v, vertical]")
	}
	c.Allowed = []string{"auto", "horizontal", "vertical"}
	c.Usage = "auto|horizontal|vertical"
	c.Normalize = func(v, _ string) string {
		if d, ok := canonicalDirection(v); ok {
			return d
		}
		return "auto"
	}
	return c
}

// Keys are the waveform policy's console keys. Stored values are clamped to
// each key's range.
var Keys = []policykit.Key[Policy]{
	policykit.Field("speed", policykit.Float(0.1, 10.0), func(p *Policy) *float64 { return &p.Speed },
		"Animation rate multiplier.", policykit.DefaultText("1.0"), policykit.UsageHint("0.1-10.0")),
	policykit.Field("density", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Density },
		"Waveform cycle density: maps [0.1,1.0] to [1.5,5.5] cycles across the panel. Higher values show more cycles and faster-apparent scrolling.",
		policykit.UsageHint("0.1-1.0")),
	policykit.Field("amplitude", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Amplitude },
		"Trace amplitude as fraction of panel height.", policykit.UsageHint("0.1-1.0")),
	policykit.Field("traces", policykit.Int(1, 8), func(p *Policy) *int { return &p.Traces },
		"Number of simultaneous waveform traces."),
	policykit.Field("persistence", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Persistence },
		"Phosphor trail length: 0.1 a short comet, 1.0 a long lingering ghost.", policykit.UsageHint("0.1-1.0")),
	policykit.Field("direction", direction(), func(p *Policy) *string { return &p.Direction },
		"Trace direction: auto, horizontal, or vertical."),
}
