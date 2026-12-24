package styles

// Core dispatch for GPIO styles.
//
// Every per-resolution style in this package is declared as a def value in its
// styles_WxH.go file: a name and surface requirements. A plain style renders
// the live-functions view (the board map where it fits, else the list; see
// adaptiveBuild); a "map" sub-style renders the board map at any size.
// Params.BuildFn remains as an escape hatch for a future bespoke layout, but
// nothing currently sets it.

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// SubMap is the sub-style that draws the 40-pin header as a board map on any
// panel, however small: position carries identity, shape and color carry
// state, with no text.
const SubMap = "map"

// SubBuses is the sub-style that lists each bus on the header in detail: its
// pins by role, how busy it is, and what is on it.
const SubBuses = "buses"

// SubPanel is the sub-style that lists the pins the display panel itself
// uses, each with what it is doing.
const SubPanel = "panel"

// Params holds the optional per-style override. The common case is the zero
// value (no override), which routes every style through adaptiveBuild — the one
// live-functions view this mode delivers.
type Params struct {
	BuildFn func(data GpioSnapshot, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a GPIO style: its identity, the text it
// needs the panel to hold, and an optional override.
type def struct {
	id   style.ID
	need style.TextNeed
	p    Params
}

var _ style.Style[GpioSnapshot] = def{}

// mapOf is the "map" sub-style of the plain style d: the same panel, drawn as
// a board map. Each panel's map style is declared with it next to its plain
// style; replace the call with a def literal to tune one panel alone.
func mapOf(d def) def {
	d.id.Sub = SubMap
	return d
}

// busesOf is the "buses" sub-style of the plain style d: the same panel,
// drawn as the bus view. Like mapOf, each panel's is declared next to its
// plain style.
func busesOf(d def) def {
	d.id.Sub = SubBuses
	return d
}

// panelOf is the "panel" sub-style of the plain style d: the same panel,
// drawn as the panel view. Like mapOf, each panel's is declared next to its
// plain style.
func panelOf(d def) def {
	d.id.Sub = SubPanel
	return d
}

func (d def) ID() style.ID { return d.id }

func (d def) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(d.need) }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(data GpioSnapshot, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(data, ctx, d)
	}
	switch d.id.Sub {
	case SubMap:
		return buildBoardMap(data, ctx)
	case SubBuses:
		return buildTextRows(data, ctx, "no buses up")
	case SubPanel:
		return buildTextRows(data, ctx, "no panel pins")
	}
	// Every plain style renders the single live-functions view: "what is the
	// header doing, right now?"
	return adaptiveBuild(data, ctx, d)
}

// PageRows is how many list rows one page of this style holds on the panel in
// ctx, or 0 when the style shows every function at once (a board map). The
// mode pages the list by it.
func (d def) PageRows(ctx style.StyleContext) int {
	switch {
	case d.p.BuildFn != nil || d.id.Sub == SubMap:
		return 0
	case d.id.Sub == SubBuses || d.id.Sub == SubPanel:
		return listCapacity(ctx)
	}
	bridge := ctx.Layout(0)
	if boardMapFits(bridge.AvailableContentWidth(), bridge.AvailableContentHeight()) {
		return 0
	}
	return listCapacity(ctx)
}

// adaptiveBuild renders the live-functions view at every panel size, so there
// is no "not implemented" fall-through and no aggregate-counter degradation (a
// tally like "Pins:N Hi:K" throws away pin identity, the one thing that
// matters). A roomy panel gets the board map; any other the list, whose rows
// the mode has already paged to what fits. Color vs mono is handled inside
// the builder.
func adaptiveBuild(data GpioSnapshot, ctx style.StyleContext, d def) style.ViewData {
	hints := ctx.Hints()
	if hints.PixelWidth == 0 || hints.PixelHeight == 0 {
		return style.ViewData{}
	}
	// On a roomy panel, draw the physical connector as a live map: position
	// carries identity (and "where"), color/shape carry state — the vivid view
	// that earns a color panel. Where a legible 20×2 pad grid will not fit, fall
	// back to the compact live-functions text list.
	bridge := ctx.Layout(0)
	if boardMapFits(bridge.AvailableContentWidth(), bridge.AvailableContentHeight()) {
		return buildBoardMap(data, ctx)
	}
	return buildListInternal(data, ctx)
}
