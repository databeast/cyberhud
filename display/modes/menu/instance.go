package menu

import (
	"image"

	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

func init() {
	displaymodes.RegisterFactory("menu", newInstance)
}

// instance implements modeapi.ModeInstance for the menu mode. It owns
// the selection: Up/Down move it, select navigates to the entry under it.
type instance struct {
	displaymodes.PanelHints
	cursor, topRow int
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string                     { return "menu" }
func (i *instance) Activate()                      {}
func (i *instance) Deactivate()                    {}
func (i *instance) ActionHandler() modeapi.Handler { return instanceHandler{i} }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		hints = textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240))
	}
	ctx := style.NewStyleContext(hints, style.NoDecor())
	rows := ctx.Layout(0).MaxVisibleRows(ctx.Metrics(tiercatalog.TierNormal))
	i.cursor, i.topRow = modekit.ClampList(i.cursor, i.topRow, rows, len(Items()))
	return buildView(hints, i.cursor, i.topRow)
}

// instanceHandler applies actions against the instance's own selection: the
// dispatcher knows neither the cursor nor how many entries there are.
type instanceHandler struct{ inst *instance }

func (h instanceHandler) HandleAction(act modeapi.Action) modeapi.Result {
	res := HandleAction(act, h.inst.cursor, len(Items()))
	h.inst.cursor += res.CursorDelta
	return res
}
