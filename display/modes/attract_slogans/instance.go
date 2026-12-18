package attract_slogans

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	displaymodes.RegisterFactory(modeID, newInstance)
}

// instance implements modeapi.ModeInstance for the slogans mode. It owns
// the region clock and the show's animator, so each region runs its own show.
type instance struct {
	displaymodes.PanelHints
	displaymodes.RegionClock
	anim animator
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env), RegionClock: displaymodes.NewRegionClock(env)}
}

func (i *instance) ID() string                     { return modeID }
func (i *instance) Activate()                      {} // frame-driven, no background work
func (i *instance) Deactivate()                    {} // frame-driven, no background work
func (i *instance) ActionHandler() modeapi.Handler { return nil }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := i.Hints(); ok {
		return buildViewAt(hints, i.Clock().Now(), &i.anim)
	}
	return style.PlainText("error")
}

// tickRate is the mode's render cadence: it animates throughout, so it asks
// for the hardware's animation rate.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration { return kit.FrameTick }

func init() {
	modeapi.RegisterTickRate(modeID, tickRate{})
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       modeID,
		Title:    "Slogans",
		Category: "Attract",
		Summary:  "Retro-futurist slogans over a synthwave horizon, with CRT, glitch and neon effects.",
		Order:    200,
		// The mode has one look per panel, so there is no sub-style to choose.
		Options: policy.Options(),
	})
	registerCommand()
}
