package cpu

import (
	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/cpu/source"
)

func init() {
	display.RegisterFactory("cpu", newInstance)
}

// instance implements modeapi.ModeInstance for the cpu mode.
type instance struct{ modeapi.PanelHints }

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: modeapi.NewPanelHints(env)}
}

func (i *instance) ID() string { return "cpu" }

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
		Actions:  actions,
	})
}
