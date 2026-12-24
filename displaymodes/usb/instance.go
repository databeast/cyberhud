package usb

import (
	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	display.RegisterFactory("usb", newInstance)
}

// instance implements modeapi.ModeInstance for the usb mode.
// It embeds PanelHints so that per-instance panel geometry is available
// from its own region.
type instance struct {
	modeapi.PanelHints
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: modeapi.NewPanelHints(env)}
}

func (i *instance) ID() string  { return "usb" }
func (i *instance) Activate()   {} // usb has no background work
func (i *instance) Deactivate() {} // usb has no background work

func (i *instance) BuildView() style.ViewData {
	// Hints come from this instance's embedded PanelHints, from its region.
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}

	res := style.ResolveStyle(usbRegistry, hints, "usb", PolicySnapshot().Substyle)
	return res.Finish(res.Style.Build(SnapshotNow(), res.Context(hints)))
}
