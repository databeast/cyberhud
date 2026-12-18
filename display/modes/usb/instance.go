package usb

import (
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	displaymodes.RegisterFactory("usb", newInstance)
}

// instance implements modeapi.ModeInstance for the usb mode.
// It embeds PanelHints so that per-instance panel geometry is available
// from its own region.
type instance struct {
	displaymodes.PanelHints
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string                     { return "usb" }
func (i *instance) Activate()                      {} // usb has no background work
func (i *instance) Deactivate()                    {} // usb has no background work
func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	// Hints come from this instance's embedded PanelHints, from its region.
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}

	res := style.ResolveStyle(usbRegistry, hints, "usb", PolicySnapshot().Substyle)
	return res.Finish(res.Style.Build(SnapshotNow(), res.Context(hints)))
}
