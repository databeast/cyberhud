package systemd

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("systemd", newInstance)
}

// instance implements displaymodes.ModeInstance for the systemd mode. It owns
// the region clock and the boot-ladder animator, so each region animates its
// own boot sequence.
type instance struct {
	displaymodes.RegionClock
	anim animator
}

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string                    { return "systemd" }
func (i *instance) Activate()                     {} // systemd has no background work
func (i *instance) Deactivate()                   {} // systemd has no background work
func (i *instance) ActionHandler() action.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := modehints.Current(); ok {
		return buildViewAt(hints, i.Clock().Now(), &i.anim)
	}
	return style.ViewData{Items: []string{"error"}}
}

func (i *instance) RenderCacheKey() uint32 {
	hints, ok := modehints.Current()
	if !ok {
		return RenderCacheKey()
	}
	now := i.Clock().Now()
	return frameCacheKey(resolveSnapshot(hints, now, &i.anim), now, style.IsFastPanel(hints))
}

// tickRate is the systemd mode's render cadence. The mode runs only for the
// length of a boot and animates throughout (rung blink, T+ counter), so it asks
// for the hardware's animation rate; frames where nothing moved are skipped by
// the cache key.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration { return frameTick }

func init() {
	region.RegisterTickRate("systemd", tickRate{})
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "systemd",
		Title:    "Systemd Boot",
		Category: "System",
		Summary:  "Boot progress and target transition diagnostics.",
		Order:    5,
		Options:  catalogOptions(),
	})
	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    "systemd",
		Summary: "Query or set systemd display options.",
		Usage:   commandUsage(),
		Handle:  HandleCommand,
	})
}

// catalogOptions is the policy's own option list, with the style option's
// allowed values filled in from the registry (which the source package cannot see).
func catalogOptions() []catalog.OptionDefinition {
	opts := source.DefaultPolicy().Options()
	for i := range opts {
		if opts[i].Key == "style" {
			opts[i].Allowed = systemdRegistry.RegisteredNames()
		}
	}
	return opts
}
