package source

import (
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// TimeFormat is the event time display format.
type TimeFormat string

const (
	Time24h TimeFormat = "24h"
	Time12h TimeFormat = "12h"
)

// TimeFormats is the time_format codec.
var TimeFormats = policykit.Enum(Time24h, Time12h)

// Policy controls runtime behavior for the schedule mode.
//
// Source is the calendar location: an http(s):// URL or a local filesystem path
// to an iCalendar (.ics) file. Refresh is how often the background fetcher
// re-reads it. The remaining fields are presentation knobs owned here so every
// panel size honours them uniformly.
type Policy struct {
	Source       string        // http(s) URL or local path to an .ics file; empty disables fetching
	Refresh      time.Duration // between calendar re-fetches, at least MinRefresh
	TimeFormat   TimeFormat
	ShowUpcoming bool   // Show the next upcoming event beneath the active one
	Font         string // "auto" or a specific font ID
}

const (
	DefaultRefresh = 300 * time.Second
	MinRefresh     = 30 * time.Second
)

// DefaultPolicy returns baseline schedule behavior.
func DefaultPolicy() Policy {
	return Policy{
		Source:       "",
		Refresh:      DefaultRefresh,
		TimeFormat:   Time24h,
		ShowUpcoming: true,
		Font:         "auto",
	}
}

// sourceCodec is source: empty (disables fetching) or a URL or path without
// whitespace control characters.
func sourceCodec() policykit.Codec[string] {
	c := policykit.String(func(v string) string {
		if strings.ContainsAny(v, "\t\n\r") {
			return "must be a URL or path without whitespace control characters"
		}
		return ""
	})
	c.Usage = "url|path"
	c.Normalize = func(v, _ string) string { return strings.TrimSpace(v) }
	return c
}

// refreshCodec is refresh_sec: whole seconds, at least MinRefresh. A stored
// zero or less is the default; a stored value below MinRefresh is raised to it.
func refreshCodec() policykit.Codec[time.Duration] {
	c := policykit.DurationSAtLeast(MinRefresh)
	c.Usage = "seconds"
	c.Normalize = func(d, def time.Duration) time.Duration {
		switch {
		case d <= 0:
			return def
		case d < MinRefresh:
			return MinRefresh
		}
		return d
	}
	return c
}

// Keys is the policy's declaration.
var Keys = []policykit.Key[Policy]{
	policykit.Field("source", sourceCodec(), func(p *Policy) *string { return &p.Source },
		"Calendar location: an http(s) URL or a local path to an .ics file."),
	policykit.Field("refresh_sec", refreshCodec(), func(p *Policy) *time.Duration { return &p.Refresh },
		"Seconds between calendar re-fetches."),
	policykit.Field("time_format", TimeFormats, func(p *Policy) *TimeFormat { return &p.TimeFormat },
		"Event time display format."),
	policykit.Field("show_upcoming", policykit.Bool(), func(p *Policy) *bool { return &p.ShowUpcoming },
		"Show the next upcoming event beneath the active one."),
	policykit.Field("font", policykit.Font(), func(p *Policy) *string { return &p.Font },
		"Font selection (auto or a registered font ID)."),
}
