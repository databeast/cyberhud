package styles

// Launch has one visual intent: the launched command's output as a terminal
// tail. Every per-resolution style is a thin `def` declaration (name + surface
// requirements + a Params flag) made by stamp in decl.go; the look itself lives
// in the shared engine in engine.go.
//
// A style only places an already-settled snapshot; it reads no clock and holds
// no per-frame state.

import (
	"github.com/databeast/cyberhud/display/modes/launch/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Params holds the hand-tweakable knobs for a single launch style.
type Params struct {
	// Color tints stderr and status lines. Panels without color mark stderr
	// lines with a "! " prefix instead.
	Color bool

	// BuildFn, when set, replaces the engine entirely for this style.
	BuildFn func(source.Snapshot, style.StyleContext, def) style.ViewData
}

// def is the declaration form of a launch style: its identity, the text it
// needs the panel to hold, and engine selection. The snapshot is the view:
// launch's styles read no policy.
type def struct {
	id   style.ID
	need style.TextNeed
	p    Params
}

var _ style.Style[source.Snapshot] = def{}

func (d def) ID() style.ID                            { return d.id }
func (d def) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(d.need) }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(snap source.Snapshot, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(snap, ctx, d)
	}
	return buildTail(snap, ctx, d)
}
