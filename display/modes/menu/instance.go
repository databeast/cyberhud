package menu

import (
	"image"

	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("menu", newInstance)
}

// instance implements displaymodes.ModeInstance for the menu mode. It owns
// the selection: Up/Down move it, select navigates to the entry under it.
type instance struct {
	cursor, topRow int
}

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string                    { return "menu" }
func (i *instance) Activate()                     {}
func (i *instance) Deactivate()                   {}
func (i *instance) ActionHandler() action.Handler { return instanceHandler{i} }

func (i *instance) BuildView() style.ViewData {
	hints, ok := modehints.Current()
	if !ok {
		hints = textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240))
	}
	i.cursor, i.topRow = style.ClampList(i.cursor, i.topRow, textlayout.MaxVisibleRows(hints, 0), len(Items()))
	return buildView(hints, i.cursor, i.topRow)
}

func (i *instance) RenderCacheKey() uint32 {
	return region.CalcRegionCacheKey(GetPolicy().Fingerprint(), i.cursor, i.topRow)
}

// instanceHandler applies actions against the instance's own selection: the
// dispatcher knows neither the cursor nor how many entries there are.
type instanceHandler struct{ inst *instance }

func (h instanceHandler) HandleAction(act action.Action, _, _ int) action.Result {
	res := HandleAction(act, h.inst.cursor, len(Items()))
	h.inst.cursor += res.CursorDelta
	return res
}
