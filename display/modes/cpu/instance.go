package cpu

import (
	"github.com/databeast/cyberhud/display/catalog"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("cpu", newInstance)
}

// instance implements displaymodes.ModeInstance for the cpu mode.
type instance struct{}

func newInstance() displaymodes.ModeInstance { return &instance{} }

func (i *instance) ID() string                    { return "cpu" }
func (i *instance) ActionHandler() action.Handler { return Handler{} }

// Activate starts the background utilization sampler.
func (i *instance) Activate() { source.Activate() }

// Deactivate stops the background utilization sampler.
func (i *instance) Deactivate() { source.Deactivate() }

func (i *instance) BuildView() style.ViewData {
	hints, ok := modehints.Current()
	if !ok {
		return style.ViewData{Items: []string{"error"}}
	}
	return BuildView(hints)
}

func (i *instance) RenderCacheKey() uint32 { return RenderCacheKey() }

func init() {
	catalog.Register(catalog.Definition{
		ID:       "cpu",
		Title:    "CPU",
		Category: "System",
		Summary:  "Live per-core CPU load as a wall of bars.",
		Order:    51,
		Options: []catalog.OptionDefinition{
			{Key: "substyle", Type: "string", Summary: "Presentation; empty picks one for each region.", Default: "", Allowed: cpuRegistry.Substyles()},
			{Key: "font", Type: "string", Summary: "Font selection (auto or a registered font ID).", Default: "auto"},
		},
	})

	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    "cpu",
		Summary: "Query or set cpu display options.",
		Usage:   "cpu [substyle=<cores-bars|combined-gauge>] [font=<auto|font-id>]",
		Handle:  HandleCommand,
	})
}
