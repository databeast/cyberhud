package thermal

import (
	"time"

	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
)

func init() {
	display.RegisterFactory("thermal", newInstance)
}

// instance implements modeapi.ModeInstance for the thermal mode.
// It manages the thermal sampler lifecycle via Activate/Deactivate.
type instance struct {
	modeapi.PanelHints
	modeapi.RegionClock
	spin spinner
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: modeapi.NewPanelHints(env), RegionClock: modeapi.NewRegionClock(env)}
}

func (i *instance) ID() string { return "thermal" }

// Activate starts the thermal sampling background goroutine.
func (i *instance) Activate() {
	source.Activate(func() time.Duration { return GetPolicy().Refresh })
}

// Deactivate stops the thermal sampling background goroutine.
func (i *instance) Deactivate() {
	source.Deactivate()
}

func (i *instance) BuildView() style.ViewData {
	// Hints come from this instance's embedded PanelHints, injected by the
	// hosting Region before Activate. Falls back to the process-wide store
	// (getPanelHints) for instances constructed outside a Region (tests, tooling),
	// then to zero-valued hints if neither source is available.
	hints, _ := i.Hints()
	return buildViewAt(hints, i.Clock().Now(), &i.spin)
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "thermal",
		Title:    "Thermal",
		Category: "System",
		Summary:  "Dedicated thermal monitoring with per-zone temperatures, history graphs, and threshold alerts.",
		Order:    65,
		Options:  policy.Options(),
		Actions:  actions,
	})
}
