package cpu

import (
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	displaymodes.RegisterFactory("cpu", newInstance)
}

// instance implements modeapi.ModeInstance for the cpu mode.
type instance struct{ displaymodes.PanelHints }

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string                     { return "cpu" }
func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

// Activate starts the background utilization sampler.
func (i *instance) Activate() { source.Activate() }

// Deactivate stops the background utilization sampler.
func (i *instance) Deactivate() { source.Deactivate() }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	return BuildView(hints)
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "cpu",
		Title:    "CPU",
		Category: "System",
		Summary:  "Live per-core CPU load as a wall of bars.",
		Order:    51,
		Options:  policy.Options(),
	})
}
