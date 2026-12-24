package power

import (
	"time"

	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

func init() {
	display.RegisterFactory("power", newInstance)
}

// instance implements modeapi.ModeInstance for the power mode. The mode has
// no animation, so it needs no region clock: a region redraws when the
// snapshot changes.
type instance struct {
	modeapi.PanelHints
	modeapi.RegionClock
	anim animator
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: modeapi.NewPanelHints(env), RegionClock: modeapi.NewRegionClock(env)}
}

func (i *instance) ID() string { return "power" }

// Activate starts the background sampler, reading the gauge the policy names.
func (i *instance) Activate() {
	source.Configure(GetPolicy().Gauge)
	source.Activate()
}

// Deactivate stops the background sampler.
func (i *instance) Deactivate() { source.Deactivate() }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	return buildViewFrom(hints, source.Latest(), GetPolicy(), i.Clock().Now(), &i.anim)
}

// frameTick is the render interval of a fast panel, which animates the
// brackets, the blink and the sweeps. A slow panel keeps the default tick: it
// shows the settled frame and redraws only when the data changes.
const frameTick = 33 * time.Millisecond

func init() {
	modeapi.RegisterTickFloor(func(modeID string, fast bool) time.Duration {
		if modeID == "power" && fast {
			return frameTick
		}
		return 0
	})
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "power",
		Title:    "Power",
		Category: "System",
		Scope:    "any",
		Summary:  "Supply health: undervoltage and throttling, battery voltage trend, and USB power faults.",
		Order:    53,
		Options:  policy.Options(),
		Actions:  actions,
	})
	policy.Register("Query or set power display options.")
}
