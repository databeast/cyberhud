package testpattern

import (
	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	display.RegisterFactory("testpattern", newInstance)
}

// instance implements modeapi.ModeInstance for the testpattern mode.
type instance struct{ modeapi.PanelHints }

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: modeapi.NewPanelHints(env)}
}

func (i *instance) ID() string { return "testpattern" }

func (i *instance) Activate() {} // testpattern has no background work

func (i *instance) Deactivate() {} // testpattern has no background work

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	view := BuildView(hints)
	state := style.ViewData{
		Sprites: view.Sprites,
	}

	return state
}
