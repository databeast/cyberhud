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
	BuildFn func(source.Snapshot, source.Policy, style.StyleContext, def) style.ViewData
}

// def is the declaration form of a launch style: name + surface requirements +
// engine selection. It implements style.Style[source.Snapshot, source.Policy].
type def struct {
	name string
	reqs style.SurfaceRequirements
	p    Params
}

var _ style.Style[source.Snapshot, source.Policy] = def{}

func (d def) Name() string                            { return d.name }
func (d def) Requirements() style.SurfaceRequirements { return d.reqs }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.reqs, hints)
}

func (d def) Build(snap source.Snapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(snap, pol, ctx, d)
	}
	return buildTail(snap, pol, ctx, d)
}
