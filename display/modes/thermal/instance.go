package thermal

import (
	"github.com/databeast/cyberhud/display/catalog"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("thermal", newInstance)
}

// instance implements displaymodes.ModeInstance for the thermal mode.
// It manages the thermal sampler lifecycle via Activate/Deactivate.
type instance struct {
	displaymodes.PanelHints
}

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string { return "thermal" }

// Activate starts the thermal sampling background goroutine.
func (i *instance) Activate() {
	source.Activate(func() int { return GetPolicy().RefreshMS })
}

// Deactivate stops the thermal sampling background goroutine.
func (i *instance) Deactivate() {
	source.Deactivate()
}

func (i *instance) ActionHandler() action.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	// Hints come from this instance's embedded PanelHints, injected by the
	// hosting Region before Activate. Falls back to the process-wide store
	// (getPanelHints) for instances constructed outside a Region (tests, tooling),
	// then to zero-valued hints if neither source is available.
	hints, ok := i.Hints()
	if !ok {
		hints, ok = modehints.Current()
		if !ok {
			hints = textlayout.TextHints{}
		}
	}
	return buildView(hints)
}

func (i *instance) RenderCacheKey() uint32 {
	snap := source.CurrentSnapshot()
	hints, _ := i.Hints()
	return RenderCacheKey(snap, 0, 0, 0, hints.PixelWidth, hints.PixelHeight)
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "thermal",
		Title:    "Thermal",
		Category: "System",
		Summary:  "Dedicated thermal monitoring with per-zone temperatures, history graphs, and threshold alerts.",
		Order:    65,
		Options:  append(source.Policy{}.Options(), catalog.OptionDefinition{Key: "substyle", Type: "string", Summary: "Presentation; empty picks one for each region.", Default: "", Allowed: thermalRegistry.Substyles()}),
	})
	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    "thermal",
		Summary: "Query or set thermal display options.",
		Usage:   "thermal [substyle=<overview|detail|thermometer|graph|minimal|...>] [font=<auto|font-id>] [refresh_ms=<ms>] [warn_threshold=<°C>] [crit_threshold=<°C>] [unit=<C|F>] [fgcolor=<thermal|cyan|green|amber|red|white|none>] [show_led=<true|false>] [show_refresh_bar=<true|false>]",
		Handle:  HandleCommand,
	})
}
