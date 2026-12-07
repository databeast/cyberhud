package attract_slogans

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory(modeID, newInstance)
}

// instance implements displaymodes.ModeInstance for the slogans mode. It owns
// the region clock and the show's animator, so each region runs its own show.
type instance struct {
	displaymodes.RegionClock
	anim animator
}

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string                    { return modeID }
func (i *instance) Activate()                     {} // frame-driven, no background work
func (i *instance) Deactivate()                   {} // frame-driven, no background work
func (i *instance) ActionHandler() action.Handler { return nil }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := modehints.Current(); ok {
		return buildViewAt(hints, i.Clock().Now(), &i.anim)
	}
	return style.ViewData{Items: []string{"error"}}
}

func (i *instance) RenderCacheKey() uint32 {
	p := GetPolicy()
	hints, ok := modehints.Current()
	if !ok {
		return region.CalcRegionCacheKey(p.Fingerprint())
	}
	now := i.Clock().Now()
	snap := resolveSnapshot(hints, now, &i.anim, p)
	return frameCacheKey(snap.Frame, now, style.IsFastPanel(hints), p)
}

// tickRate is the mode's render cadence: it animates throughout, so it asks
// for the hardware's animation rate.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration { return kit.FrameTick }

func init() {
	region.RegisterTickRate(modeID, tickRate{})
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       modeID,
		Title:    "Slogans",
		Category: "Attract",
		Summary:  "Retro-futurist slogans over a synthwave horizon, with CRT, glitch and neon effects.",
		Order:    200,
		Options:  catalogOptions(),
	})
	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    modeID,
		Summary: "Query or set slogans display options.",
		Usage:   commandUsage(),
		Handle:  HandleCommand,
	})
}

// catalogOptions is the policy's option list, with the style option's
// allowed values filled in from the registry.
func catalogOptions() []catalog.OptionDefinition {
	opts := source.DefaultPolicy().Options()
	for i := range opts {
		if opts[i].Key == "style" {
			opts[i].Allowed = styleValues()
		}
	}
	return opts
}

// styleValues is every value the style key accepts: auto, then each
// registered style.
func styleValues() []string {
	return append([]string{source.AutoStyle}, slogansRegistry.RegisteredNames()...)
}
