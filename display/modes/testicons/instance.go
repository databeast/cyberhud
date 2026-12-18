package testicons

import (
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/style"
)

var nowFunc = time.Now

func init() {
	displaymodes.RegisterFactory("testicons", newInstance)
}

// instance implements modeapi.ModeInstance for the testicons mode.
type instance struct{ displaymodes.PanelHints }

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string { return "testicons" }

func (i *instance) Activate() {} // testicons has no background work

func (i *instance) Deactivate() {} // testicons has no background work

func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	view := BuildView(hints, nowFunc())
	state := style.ViewData{
		Sprites: view.Sprites,
	}

	return state
}
