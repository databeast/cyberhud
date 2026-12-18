package ticker

import (
	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/ticker/source"
)

type Policy = source.Policy

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// policy is the mode's live policy; source.Keys declares it. Every change is
// handed to the feed, which discards its strips when the direction leaves
// horizontal or auto-scroll stops. The set and get sub-commands manage the
// ticker text.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:     "ticker",
	Default:  source.DefaultPolicy,
	Keys:     source.Keys,
	OnChange: func(_, next Policy) { source.ReplacePolicy(next) },
	Subcommands: map[string]func([]string) string{
		"set": handleSet,
		"get": handleGet,
	},
	PostApply: fitnessNotesPostApply,
	Usage:     "ticker set <text> | ticker get | ticker [font=<auto|font-id>] [font_tier=<auto|small|normal|large|fullsize>] [line_mode=<truncate|clip>] [direction=<vertical|horizontal|none>] [auto_scroll_ms=<n>] [accent=<name>] [show_glow=<true|false>]",
})

func init() {
	// The ticker's frame, when turned on, draws in its accent color.
	border.Decoration.RegisterModeDefault("ticker", decorations.Static(decorations.Values{border.KeyColor: string(decorations.Accent)}))
}

// PolicySnapshot returns the current ticker policy.
func PolicySnapshot() Policy { return policy.Get() }

// SetPolicy replaces the ticker policy, normalizing it first.
func SetPolicy(p Policy) { policy.Set(p) }
