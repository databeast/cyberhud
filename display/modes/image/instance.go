package image

import (
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	displaymodes.RegisterFactory("image", newInstance)
}

// instance implements modeapi.ModeInstance for the image mode.
type instance struct{ displaymodes.PanelHints }

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string                     { return "image" }
func (i *instance) Activate()                      {} // image has no background work
func (i *instance) Deactivate()                    {} // image has no background work
func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	return BuildView(hints)
}
