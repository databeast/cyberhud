package system

import (
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets/icons"
)

func init() {
	displaymodes.RegisterFactory("system", newInstance)
}

// instance implements modeapi.ModeInstance for the system mode.
type instance struct{ displaymodes.PanelHints }

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string                     { return "system" }
func (i *instance) Activate()                      {} // system has no background work
func (i *instance) Deactivate()                    {} // system has no background work
func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	return BuildView(hints, icons.Get)
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "system",
		Title:    "System",
		Category: "System",
		Summary:  "Host, uptime, and IP address information.",
		Order:    50,
		Options:  policy.Options(),
	})
}
