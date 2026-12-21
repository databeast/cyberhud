package attractkit

import (
	"sort"

	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// How a single-scene attract mode declares its styles.
//
// Every supported resolution has its own file in the mode's styles package,
// styles_<W>x<H>.go, holding one declaration (a Def) and one build function per
// capability at that size. A Def and its function are the unit of change:
// editing one panel's look touches that pair in one file and nothing else.
//
// Each build function calls the engine first (StageBuild, which runs Stage on
// the mode's scene; a mode whose scene depends on its knobs or on the panel's
// shape has its own stageBuild) and returns its view; anything after that call is this panel's
// own. For example, to add something to a big panel:
//
//	func buildColorFast800x480(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
//		vd := kit.StageBuild(v, ctx, d.Params)
//		// A big panel has room for more.
//		return vd
//	}
//
// The scene itself is drawn in the mode's scene package, sized to the panel from
// the canvas it is given; a style does not draw it, it places the finished
// picture and chooses which effects the panel gets.

// ParamsOf holds the hand-tweakable knobs for a single per-resolution style of
// a mode whose own knobs are X. The zero value is the engine with every effect
// the panel supports.
type ParamsOf[X any] struct {
	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge.
	Decor decorations.Defaults
	// BuildFn is the style's own build function and its entry point.
	BuildFn func(v ViewOf[X], ctx style.StyleContext, d DefOf[X]) style.ViewData
}

// Params is ParamsOf for a mode with no knobs of its own.
type Params = ParamsOf[None]

// DefOf is the declaration form of a style: the panel it targets (its
// identity) and its Params. It implements style.Style[ViewOf[X]].
type DefOf[X any] struct {
	Panel  style.ID
	Params ParamsOf[X]
	// Default puts the style first in its capability's group, so it wins
	// fitness ties there (see StyleSetOf.Ordered).
	Default bool
}

// Def is DefOf for a mode with no knobs of its own.
type Def = DefOf[None]

var _ style.Style[View] = Def{}

func (d DefOf[X]) ID() style.ID { return d.Panel }

// DecorationDefaults implements style.DecorationDefaulter.
func (d DefOf[X]) DecorationDefaults() decorations.Defaults { return d.Params.Decor }

func (d DefOf[X]) Requirements() style.SurfaceRequirements { return d.Panel.Requirements() }

func (d DefOf[X]) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

// Build runs the style's build function. A Def declared without one draws
// nothing.
func (d DefOf[X]) Build(v ViewOf[X], ctx style.StyleContext) style.ViewData {
	if d.Params.BuildFn == nil {
		vd := style.ViewData{}
		modekit.GuardEmptyItems(&vd)
		return vd
	}
	return d.Params.BuildFn(v, ctx, d)
}

// StyleSetOf collects a mode's style declarations as they are declared, so
// the registry needs no hand-kept list. A styles package declares one set and
// adds each Def to it:
//
//	var ColorFast240x240Style = Set.Add(kit.Def{
//		Panel:   style.ID{Cap: style.ColorFast, W: 240, H: 240},
//		Params:  kit.Params{BuildFn: buildColorFast240x240},
//		Default: true,
//	})
type StyleSetOf[X any] struct{ defs []DefOf[X] }

// StyleSet is StyleSetOf for a mode with no knobs of its own.
type StyleSet = StyleSetOf[None]

// Add adds d to the set and returns it, so the declaring variable keeps its
// value.
func (s *StyleSetOf[X]) Add(d DefOf[X]) DefOf[X] {
	s.defs = append(s.defs, d)
	return d
}

// Ordered is the set in registration order: by capability, lowest first;
// within a capability the Default style first, then by panel area, smallest
// first, a portrait panel before its landscape twin.
func (s *StyleSetOf[X]) Ordered() []DefOf[X] {
	out := append([]DefOf[X](nil), s.defs...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Panel.Cap != b.Panel.Cap {
			return a.Panel.Cap < b.Panel.Cap
		}
		if a.Default != b.Default {
			return a.Default
		}
		if aa, ba := a.Panel.W*a.Panel.H, b.Panel.W*b.Panel.H; aa != ba {
			return aa < ba
		}
		return a.Panel.W < b.Panel.W
	})
	return out
}

// NewRegistryOf is the style registry of a mode whose own knobs are X, over
// defs in registration order.
func NewRegistryOf[X any](defs ...DefOf[X]) *RegistryOf[X] {
	all := make([]style.Style[ViewOf[X]], len(defs))
	for i, d := range defs {
		all[i] = d
	}
	return style.NewRegistry(all...)
}

// NewRegistry is NewRegistryOf for a mode with no knobs of its own.
func NewRegistry(defs ...Def) *Registry { return NewRegistryOf(defs...) }
