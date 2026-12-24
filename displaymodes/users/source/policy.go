package source

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// Paging bounds. A slow panel never pages faster than SlowPageFloor, so an
// e-paper panel is not refreshed every few seconds.
const (
	DefaultPage   = 6 * time.Second
	MinPage       = 2 * time.Second
	MaxPage       = 10 * time.Minute
	SlowPageFloor = 30 * time.Second
)

// Effects switches each login and logout effect off. It stores opt-outs so its
// zero value is every effect on. A slow panel draws none of them regardless.
// Read the switches through the methods.
type Effects struct {
	NoDecrypt bool
	NoFade    bool
	NoFlash   bool
}

// Decrypt: a new session's cells resolve out of scrambled glyphs.
func (e Effects) Decrypt() bool { return !e.NoDecrypt }

// Fade: a new session fades in, an ended one fades out, and pages fade
// into each other.
func (e Effects) Fade() bool { return !e.NoFade }

// Flash: a new session shows in green and an ended one in red, on panels with
// color.
func (e Effects) Flash() bool { return !e.NoFlash }

// AllEffects is every effect on: the default look.
func AllEffects() Effects { return Effects{} }

// boolAllowed is the allowed-values list of every effect switch.
var boolAllowed = []string{"true", "false"}

// EffectKeys lists every effect switch, in display order. Each carries its
// catalog option as a literal OptionDefinition, which is what buildtools/doccheck
// matches against the documentation.
var EffectKeys = []policykit.Switch[Effects]{
	{Option: catalog.OptionDefinition{Key: "decrypt", Type: "bool", Summary: "Resolve a new session's text out of scrambled glyphs.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoDecrypt }},
	{Option: catalog.OptionDefinition{Key: "fade", Type: "bool", Summary: "Fade sessions in and out, and fade between pages.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoFade }},
	{Option: catalog.OptionDefinition{Key: "flash", Type: "bool", Summary: "Show a new session in green and an ended one in red.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoFlash }},
}

// Policy captures the users mode's runtime-configurable parameters.
type Policy struct {
	// Page is how long each page of sessions stays up when they do not all fit.
	Page    time.Duration
	Effects Effects
}

// DefaultPolicy returns the default users policy.
func DefaultPolicy() Policy {
	return Policy{Page: DefaultPage, Effects: AllEffects()}
}

// PageFor is how long a page stays up on a panel that is fast or slow.
func (p Policy) PageFor(fast bool) time.Duration {
	if fast {
		return p.Page
	}
	return max(p.Page, SlowPageFloor)
}

// Keys is the policy's declaration: the page time, then one switch per effect.
var Keys = []policykit.Key[Policy]{
	policykit.Field("page_s", policykit.DurationS(MinPage, MaxPage), func(p *Policy) *time.Duration { return &p.Page },
		"Seconds each page of sessions stays up when they do not all fit."),
	policykit.Switches(func(p *Policy) *Effects { return &p.Effects }, EffectKeys...),
}
