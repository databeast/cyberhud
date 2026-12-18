package systemd

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	displaymodes.RegisterFactory(string(displaymodes.Systemd), newInstance)
}

// instance implements modeapi.ModeInstance for the systemd mode. It owns
// the region clock and the boot-ladder animator, so each region animates its
// own boot sequence.
type instance struct {
	displaymodes.PanelHints
	displaymodes.RegionClock
	anim animator
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env), RegionClock: displaymodes.NewRegionClock(env)}
}

func (i *instance) ID() string                     { return "systemd" }
func (i *instance) Activate()                      {} // systemd has no background work
func (i *instance) Deactivate()                    {} // systemd has no background work
func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := i.Hints(); ok {
		return buildViewAt(hints, i.Clock().Now(), &i.anim)
	}
	return style.PlainText("error")
}

// handoffMode is the mode the boot screen hands its region to.
const handoffMode = displaymodes.Dashboard

// Next implements modeapi.Successor: once boot has completed and been shown
// for source.BootHold, the region moves on to the dashboard. The render loop
// asks only when this instance was started as the boot mode, and acts once
// (Req 27.4), so choosing systemd by hand later keeps it on screen.
func (i *instance) Next(now time.Time) (modeapi.ModeID, bool) {
	return handoffMode, source.BootHandoffDue(now)
}

// tickRate is the systemd mode's render cadence. The mode runs only for the
// length of a boot and animates throughout (rung blink, T+ counter), so it asks
// for the hardware's animation rate.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration { return frameTick }

func init() {
	modeapi.RegisterTickRate("systemd", tickRate{})
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "systemd",
		Title:    "Systemd Boot",
		Category: "System",
		Summary:  "Boot progress and target transition diagnostics.",
		Order:    5,
		// systemd has one look, so there is no sub-style to choose; the style
		// for each region is picked from its size.
		Options: policy.Options(),
		// The boot screen starts on its own and hands off (D14).
		SkipCycle: true,
	})
}
