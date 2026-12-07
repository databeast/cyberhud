package load

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("load", newInstance)
}

// instance implements displaymodes.ModeInstance for the load mode. It embeds
// the region clock, whose frame instant drives the alarm pulse.
type instance struct {
	displaymodes.RegionClock
}

func newInstance() displaymodes.ModeInstance { return &instance{} }

func (i *instance) ID() string                    { return "load" }
func (i *instance) ActionHandler() action.Handler { return Handler{} }

// Activate starts the background process sampler.
func (i *instance) Activate() { source.Activate() }

// Deactivate stops the background process sampler.
func (i *instance) Deactivate() { source.Deactivate() }

func (i *instance) BuildView() style.ViewData {
	hints, ok := modehints.Current()
	if !ok {
		return style.ViewData{Items: []string{"error"}}
	}
	return buildViewAt(hints, i.Clock().Now())
}

func (i *instance) RenderCacheKey() uint32 {
	hints, ok := modehints.Current()
	if !ok {
		return RenderCacheKey()
	}
	return frameCacheKey(source.Latest(), i.Clock().Now(), style.IsFastPanel(hints))
}

// tickRate is the load mode's render cadence: fast enough for the alarm pulse.
// Frames where nothing moved (no alarm, or a slow panel) are skipped by the
// cache key, so a calm box costs one redraw per reading.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration { return frameTick }

func init() {
	region.RegisterTickRate("load", tickRate{})
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "load",
		Title:    "Load",
		Category: "System",
		Summary:  "Processes straining the system right now, and why.",
		Order:    52,
		Options: []catalog.OptionDefinition{
			{Key: "style", Type: "string", Summary: "Visual presentation style.", Default: "", Allowed: loadRegistry.RegisteredNames()},
			{Key: "font", Type: "string", Summary: "Font selection (auto or a registered font ID).", Default: "auto"},
		},
	})

	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    "load",
		Summary: "Query or set load display options.",
		Usage:   "load [style=<name>] [font=<auto|font-id>]",
		Handle:  HandleCommand,
	})
}
