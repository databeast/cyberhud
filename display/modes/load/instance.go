package load

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	displaymodes.RegisterFactory("load", newInstance)
}

// instance implements modeapi.ModeInstance for the load mode. It embeds
// the region clock, whose frame instant drives the alarm pulse.
type instance struct {
	displaymodes.PanelHints
	displaymodes.RegionClock
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env), RegionClock: displaymodes.NewRegionClock(env)}
}

func (i *instance) ID() string                     { return "load" }
func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

// Activate starts the background process sampler.
func (i *instance) Activate() { source.Activate() }

// Deactivate stops the background process sampler.
func (i *instance) Deactivate() { source.Deactivate() }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	return buildViewAt(hints, i.Clock().Now())
}

// tickRate is the load mode's render cadence: fast enough for the alarm pulse.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration { return frameTick }

func init() {
	modeapi.RegisterTickRate("load", tickRate{})
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "load",
		Title:    "Load",
		Category: "System",
		Summary:  "Processes straining the system right now, and why.",
		Order:    52,
		Options:  policy.Options(),
	})
}
