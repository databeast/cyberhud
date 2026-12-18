package schedule

import (
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/schedule/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/host"
)

func init() {
	displaymodes.RegisterFactory("schedule", newInstance)
}

// instance implements modeapi.ModeInstance for the schedule mode. It owns
// the calendar-fetcher lifecycle via Activate/Deactivate and reads its Region's
// geometry from the embedded PanelHints.
type instance struct {
	displaymodes.PanelHints
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string { return "schedule" }

// Activate starts the background calendar fetcher.
func (i *instance) Activate() {
	source.Activate()
}

// Deactivate stops the background calendar fetcher.
func (i *instance) Deactivate() {
	source.Deactivate()
}

func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := i.Hints(); ok {
		return BuildView(host.Now(), hints)
	}
	return style.PlainText("error")
}
