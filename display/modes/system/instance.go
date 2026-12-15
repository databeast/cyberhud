package system

import (
	"github.com/databeast/cyberhud/display/catalog"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets/icons"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("system", newInstance)
}

// instance implements displaymodes.ModeInstance for the system mode.
type instance struct{}

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string                    { return "system" }
func (i *instance) Activate()                     {} // system has no background work
func (i *instance) Deactivate()                   {} // system has no background work
func (i *instance) ActionHandler() action.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	hints, ok := modehints.Current()
	if !ok {
		return style.ViewData{Items: []string{"error"}}
	}
	view := BuildView(hints, icons.Get)
	state := style.ViewData{
		Items: view.Items,

		Sprites:     view.Sprites,
		StyleReport: view.StyleReport,
	}

	return state
}

func (i *instance) RenderCacheKey() uint32 {
	return RenderCacheKey()
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "system",
		Title:    "System",
		Category: "System",
		Summary:  "Host, uptime, and IP address information.",
		Order:    50,
		Options: []catalog.OptionDefinition{
			{Key: "substyle", Type: "string", Summary: "Presentation; empty picks one for each region.", Default: "", Allowed: systemRegistry.Substyles()},
			{Key: "font", Type: "string", Summary: "Font selection (auto or a registered font ID).", Default: "auto"},
		},
	})
	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    "system",
		Summary: "Query or set system display options.",
		Usage:   "system [substyle=<default|compact>] [font=<auto|font-id>]",
		Handle:  HandleCommand,
	})
}
