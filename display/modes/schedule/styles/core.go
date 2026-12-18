// Package styles holds the hand-crafted presentation layer for the schedule
// display mode.
//
// Schedule has one visual intent: answer "what is on right now". The primary
// row is the active event's title, sized as large as the panel allows; a
// secondary row carries its time window; a third, optional row previews the
// next upcoming event. When nothing is active the view states that plainly and,
// when configured, counts down to the next event instead.
//
// There is exactly one look. It adapts to the panel through the font tier it
// picks for the title rather than splitting into separate named layouts, so
// every per-resolution style here is a thin declaration (name + surface
// requirements + a capability flag); the layout itself lives in adaptiveBuild.
// A style only places an already-settled snapshot — it reads no clock of its
// own; the active-event selection happens in the mode's render path against the
// current instant and arrives pre-resolved in the view model.
package styles

import (
	"github.com/databeast/cyberhud/display/modes/schedule/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// schedulePaddingPct is the inset the layout is solved against, matching the
// value carried back to the renderer in ViewData.PaddingPct.
const schedulePaddingPct = 6

// Params holds the per-style knobs.
type Params struct {
	// Color engages the accent palette on capable panels.
	Color bool
	// BuildFn, when set, replaces adaptiveBuild for this style.
	BuildFn func(source.View, style.StyleContext, def) style.ViewData
}

// def is the declaration form of a schedule style: its identity, the text it
// needs the panel to hold, and Params. It implements style.Style[source.View].
type def struct {
	id   style.ID
	need style.TextNeed
	p    Params
}

var _ style.Style[source.View] = def{}

func (d def) ID() style.ID { return d.id }

func (d def) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(d.need) }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(v, ctx, d)
	}
	return adaptiveBuild(v, ctx, d)
}
