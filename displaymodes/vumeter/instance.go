package vumeter

import (
	"time"

	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

func init() {
	display.RegisterFactory("vumeter", newInstance)
}

// instance implements modeapi.ModeInstance for the vumeter mode. It owns the
// region clock and the meter ballistics, so each region smooths its own meter.
type instance struct {
	modeapi.PanelHints
	modeapi.RegionClock
	ballistics ballistics
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: modeapi.NewPanelHints(env), RegionClock: modeapi.NewRegionClock(env)}
}

func (i *instance) ID() string { return "vumeter" }

// Activate starts the background connection to the audio server.
func (i *instance) Activate() { source.Activate() }

// Deactivate drops the connection to the audio server.
func (i *instance) Deactivate() { source.Deactivate() }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	return buildViewAt(hints, i.Clock().Now(), &i.ballistics)
}

// tickRate is the vumeter mode's render cadence. The meter moves with the
// sound, so it asks for a fast tick on the panels that can keep up.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration { return frameTick }

func init() {
	modeapi.RegisterTickRate("vumeter", tickRate{})
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "vumeter",
		Title:    "VU Meter",
		Category: "System",
		Summary:  "Live output level meter: segmented LEDs, bar or needle.",
		Order:    53,
		Options:  policy.Options(),
		Actions:  actions,
	})
}
