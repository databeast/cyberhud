package source

import (
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// Policy captures all runtime-configurable parameters for the pager display mode.
type Policy struct {
	Source      string        // Absolute path to file, pipe, or socket; empty = no source configured.
	ScrollSpeed int           // Pixels per second for smooth scroll [1..1000], default 60.
	TypeSpeed   int           // Characters per second for typer [1..1000], default 30.
	MaxLines    int           // Buffer capacity [1..1000], default 24.
	Scan        time.Duration // Reconnect/retry interval [100ms..30s], default 500ms.
	Font        string        // Font family identifier; empty = auto.
	Substyle    string        // "" (automatic), "smooth" or "typer"
	FadeOut     time.Duration // Fade-out duration for page transitions, default 300ms.
	FadeIn      time.Duration // Fade-in duration for page transitions, default 300ms.
	LineTime    time.Duration // Per-line reading time for page cadence, default 1s.
	MaxWait     time.Duration // Max wait for a full page, default 30s.
}

// DefaultPolicy returns the default pager policy with all fields initialized.
func DefaultPolicy() Policy {
	return Policy{
		Source:      "",
		ScrollSpeed: 60,
		TypeSpeed:   30,
		MaxLines:    24,
		Scan:        500 * time.Millisecond,
		Font:        "",
		Substyle:    "",
		FadeOut:     300 * time.Millisecond,
		FadeIn:      300 * time.Millisecond,
		LineTime:    time.Second,
		MaxWait:     30 * time.Second,
	}
}

// sourceCodec is source: empty (no source) or a path ValidateSource accepts.
func sourceCodec() policykit.Codec[string] {
	c := policykit.String(func(v string) string {
		if v == "" {
			return ""
		}
		if err := ValidateSource(v); err != nil {
			return err.Error()
		}
		return ""
	})
	c.Usage = "path"
	c.Normalize = func(v, _ string) string { return strings.TrimSpace(v) }
	return c
}

// scrollSpeedCodec is scroll_speed: the console accepts any integer and the
// stored value is clamped to 1..1000.
func scrollSpeedCodec() policykit.Codec[int] {
	c := policykit.IntAny()
	c.Usage = "1-1000"
	c.Normalize = func(v, _ int) int { return min(max(v, 1), 1000) }
	return c
}

// trimmed is free text with surrounding space dropped.
func trimmed(usage string) policykit.Codec[string] {
	c := policykit.String(nil)
	c.Usage = usage
	c.Normalize = func(v, _ string) string { return strings.TrimSpace(v) }
	return c
}

// SourceKeys are the keys before substyle, which the mode declares from its
// registry, and AfterSubstyleKeys the keys after it.
var (
	SourceKeys = []policykit.Key[Policy]{
		policykit.Field("source", sourceCodec(), func(p *Policy) *string { return &p.Source },
			"Absolute path to file, pipe, or socket to tail."),
		policykit.Field("scroll_speed", scrollSpeedCodec(), func(p *Policy) *int { return &p.ScrollSpeed },
			"Pixels per second for smooth scroll (1-1000)."),
		policykit.Field("type_speed", policykit.Int(1, 1000), func(p *Policy) *int { return &p.TypeSpeed },
			"Characters per second for typer (1-1000)."),
		policykit.Field("max_lines", policykit.Int(1, 1000), func(p *Policy) *int { return &p.MaxLines },
			"Maximum buffered lines (1-1000)."),
		policykit.Field("scan_ms", policykit.DurationMS(100*time.Millisecond, 30*time.Second), func(p *Policy) *time.Duration { return &p.Scan },
			"Reconnect interval in milliseconds (100-30000)."),
		policykit.Field("font", trimmed("name"), func(p *Policy) *string { return &p.Font },
			"Font family identifier or empty for auto."),
	}
	AfterSubstyleKeys = []policykit.Key[Policy]{
		policykit.Field("fade_out_ms", policykit.DurationMSAtLeast(0), func(p *Policy) *time.Duration { return &p.FadeOut },
			"Fade-out duration in ms for page transitions."),
		policykit.Field("fade_in_ms", policykit.DurationMSAtLeast(0), func(p *Policy) *time.Duration { return &p.FadeIn },
			"Fade-in duration in ms for page transitions."),
		policykit.Field("line_time_ms", policykit.DurationMSAtLeast(time.Millisecond), func(p *Policy) *time.Duration { return &p.LineTime },
			"Per-line reading time in ms for page cadence."),
		policykit.Field("max_wait_s", policykit.DurationSAtLeast(time.Second), func(p *Policy) *time.Duration { return &p.MaxWait },
			"Max wait seconds for a full page before partial display."),
	}
)
