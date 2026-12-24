package style

import (
	"fmt"
	"log"
	"strconv"

	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/highlight"
	"github.com/databeast/cyberhud/display/modeid"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/wallpaper"
)

// The style contract: a style's identity, the interface every mode's styles
// implement, a mode's registry of them, and resolving the one that draws a
// region.

// ID is a style's identity. A panel-grid style is a capability and a size,
// with an optional sub-style; a named style has a name instead. Its Name is derived, so it cannot disagree with what the style
// requires.
type ID struct {
	Cap   Capability
	W, H  int
	Sub   string
	Named string
}

// Name is the style's name: "<cap>-<W>x<H>", with "-<sub>" for a sub-style,
// or the name of a named style.
func (id ID) Name() string {
	if id.Named != "" {
		return id.Named
	}
	n := id.Cap.String() + "-" + strconv.Itoa(id.W) + "x" + strconv.Itoa(id.H)
	if id.Sub != "" {
		n += "-" + id.Sub
	}
	return n
}

// Requirements is the surface a style of this identity needs: its
// capability and at least its size.
func (id ID) Requirements() SurfaceRequirements {
	return SurfaceRequirements{MinWidth: id.W, MinHeight: id.H, Capability: id.Cap}
}

// TextNeed is the least text a style needs the panel to hold: rows of text
// and characters per row (0 is no minimum).
type TextNeed struct {
	Rows, Chars int
}

// RequirementsWith is Requirements with the text the style needs.
func (id ID) RequirementsWith(n TextNeed) SurfaceRequirements {
	r := id.Requirements()
	r.MinRows, r.MinCharsPerLine = n.Rows, n.Chars
	return r
}

// Substyle is the sub-style the style belongs to: its Sub, a named style's
// own name, or "" for a plain panel-grid style.
func (id ID) Substyle() string {
	if id.Named != "" {
		return normalizeName(id.Named)
	}
	return normalizeName(id.Sub)
}

// Style is one way a mode draws a panel. M is the mode's view model: what
// the mode's BuildView derived from its data and its policy for this frame.
// A style sees only that, never the raw policy.
type Style[M any] interface {
	ID() ID
	Requirements() SurfaceRequirements
	Supports(hints textlayout.TextHints) Fitness
	Build(m M, ctx StyleContext) ViewData
}

// Decor is the decorations a frame is drawn with, already resolved for the
// mode, the style and the panel.
type Decor struct {
	Border    border.Settings
	Wallpaper wallpaper.Settings
	Highlight highlight.Settings
}

// ResolveDecor is the decorations of mode on the panel in hints, with a
// style's decoration defaults (nil for none) layered over the mode's.
func ResolveDecor(mode modeid.ID, defaults decorations.Defaults, hints textlayout.TextHints) Decor {
	panel := decorations.PanelFor(hints)
	return Decor{
		Border:    border.Resolve(mode, defaults.For(border.Name), panel),
		Wallpaper: wallpaper.Resolve(mode, defaults.For(wallpaper.Name), panel),
		Highlight: highlight.Resolve(mode, defaults.For(highlight.Name), panel),
	}
}

// NoDecor is no border, no wallpaper and no highlight effect, for a context
// built outside style resolution.
func NoDecor() Decor {
	return Decor{
		Wallpaper: wallpaper.Settings{Type: wallpaper.None},
		Highlight: highlight.Settings{Select: highlight.SelectNone, Idle: highlight.IdleNone},
	}
}

// Decor is the frame's resolved decorations: the border frame drawn over it
// (a style that wants its content clear insets by Decor().Border.Inset())
// and the wallpaper drawn beneath.
func (ctx StyleContext) Decor() Decor { return ctx.decor }

// Catalog is the region's font catalog.
func (ctx StyleContext) Catalog() tiercatalog.Catalog { return ctx.catalog }

// Registry is the ordered set of one mode's styles.
type Registry[M any] struct {
	styles []Style[M]
	byName map[string]Style[M]
}

// NewRegistry is the registry of styles, in registration order: the order
// fitness ties are broken in. It panics on no styles and on two styles with
// one name.
func NewRegistry[M any](styles ...Style[M]) *Registry[M] {
	if len(styles) == 0 {
		panic("style: NewRegistry requires at least one style")
	}
	r := &Registry[M]{byName: make(map[string]Style[M], len(styles))}
	for _, s := range styles {
		name := s.ID().Name()
		key := normalizeName(name)
		if _, exists := r.byName[key]; exists {
			registryProblem("style %q is registered twice in one registry", name)
		}
		auditStyleName(name, s.Requirements())
		r.styles = append(r.styles, s)
		r.byName[key] = s
	}
	return r
}

// Lookup is the style named name, case-insensitively, or nil.
func (r *Registry[M]) Lookup(name string) Style[M] { return r.byName[normalizeName(name)] }

// Enumerate is every style in registration order; the slice is a copy.
func (r *Registry[M]) Enumerate() []Style[M] {
	return append([]Style[M](nil), r.styles...)
}

// RegisteredNames is every style's name in registration order.
func (r *Registry[M]) RegisteredNames() []string {
	names := make([]string, len(r.styles))
	for i, s := range r.styles {
		names[i] = s.ID().Name()
	}
	return names
}

// Normalize is the registered style's name for a name that matches it
// case-insensitively after trimming, or "" when none does, so a caller can
// tell an invalid name from a valid one.
func (r *Registry[M]) Normalize(name string) string {
	if s := r.Lookup(name); s != nil {
		return s.ID().Name()
	}
	return ""
}

// BestFitName is the name of the style that fits the panel in hints best
// for mode.
func (r *Registry[M]) BestFitName(hints textlayout.TextHints, mode modeid.ID) string {
	s, _ := r.choose(hints, string(mode), "")
	return s.ID().Name()
}

// BestFitCapability is the capability of the style that fits the panel in
// hints best for mode: the capability the mode draws for.
func (r *Registry[M]) BestFitCapability(hints textlayout.TextHints, mode modeid.ID) Capability {
	s, _ := r.choose(hints, string(mode), "")
	return s.Requirements().Capability
}

// BestFitIsSlow reports whether the style that fits the panel in hints best
// for mode is for a slow-refresh panel.
func (r *Registry[M]) BestFitIsSlow(hints textlayout.TextHints, mode modeid.ID) bool {
	return !r.BestFitCapability(hints, mode).Fast()
}

// Substyles is the registry's distinct sub-styles in registration order,
// without the plain styles' empty one.
func (r *Registry[M]) Substyles() []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range r.styles {
		sub := s.ID().Substyle()
		if sub == "" || seen[sub] {
			continue
		}
		seen[sub] = true
		out = append(out, sub)
	}
	return out
}

// NormalizeSubstyle is sub lowercased and trimmed when it is one of the
// registry's sub-styles, and "" (automatic) otherwise.
func (r *Registry[M]) NormalizeSubstyle(sub string) string {
	sub = normalizeName(sub)
	for _, s := range r.Substyles() {
		if s == sub {
			return sub
		}
	}
	return ""
}

// Resolved is the style chosen for one region and everything decided with
// it: why it was chosen, the decorations it is drawn with, and its report.
type Resolved[M any] struct {
	Style  Style[M]
	Reason string
	Decor  Decor
	Report StyleReport

	// pins collects this frame's noted pins (see StyleContext.NotePin).
	pins *pinLog
}

// Context is a context for building the chosen style: the region's, with
// the resolved decorations and the frame's pin collector.
func (r Resolved[M]) Context(hints textlayout.TextHints) StyleContext {
	ctx := NewStyleContext(hints, r.Decor)
	ctx.pins = r.pins
	return ctx
}

// Finish completes a view the chosen style built: its report (with the
// reasons for any pinned fonts) and the decorations it was built with.
func (r Resolved[M]) Finish(vd ViewData) ViewData {
	vd.StyleReport = r.Report
	vd.StyleReport.Pins = mergePins(vd.Text.Pins(), r.pins)
	d := r.Decor
	vd.Decor = &d
	return vd
}

// mergePins is the row pins followed by the noted ones, without repeats.
func mergePins(rows []string, noted *pinLog) []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, p := range rows {
		add(p)
	}
	if noted != nil {
		for _, p := range noted.reasons {
			add(p)
		}
	}
	return out
}

// ResolveStyle chooses the style that draws one region, in one pass: the
// chosen sub-style's best fit, when one fits the region; else the panel's
// alias for the mode, when its style fits; else the best fit of the whole
// registry. It resolves the decorations the style is drawn with.
func ResolveStyle[M any](r *Registry[M], hints textlayout.TextHints, mode modeid.ID, substyle string) Resolved[M] {
	s, reason := r.choose(hints, string(mode), substyle)
	var defaults decorations.Defaults
	if dd, ok := s.(DecorationDefaulter); ok {
		defaults = dd.DecorationDefaults()
	}
	return Resolved[M]{
		Style:  s,
		Reason: reason,
		Decor:  ResolveDecor(mode, defaults, hints),
		pins:   &pinLog{},
		Report: StyleReport{
			Name:       s.ID().Name(),
			Reason:     reason,
			HasCapInfo: true,
			PanelCap:   hints.Capability,
			StyleCap:   s.Requirements().Capability,
		},
	}
}

func (r *Registry[M]) choose(hints textlayout.TextHints, modeID, substyle string) (Style[M], string) {
	if !hints.Capability.Valid() {
		panic(fmt.Sprintf("style: mode %q resolved a style against hints with no capability (%dx%d, product %q)",
			modeID, hints.PixelWidth, hints.PixelHeight, hints.PanelProduct))
	}
	if sub := normalizeName(substyle); sub != "" {
		if s, fit := r.best(hints, func(s Style[M]) bool { return s.ID().Substyle() == sub }); s != nil && fit >= Full {
			return s, "substyle"
		}
	}
	if hints.PanelProduct != "" {
		if name, ok := LookupCompound(hints.PanelProduct, hints.ScreenName, modeID); ok {
			s := r.Lookup(name)
			switch {
			case s == nil:
				log.Printf("style-alias: unresolved alias %q for mode %q on product %q — falling back to fitness", name, modeID, hints.PanelProduct)
			case s.Supports(hints) >= Full:
				return s, "alias"
			}
		}
	}
	s, _ := r.best(hints, func(Style[M]) bool { return true })
	return s, "fitness"
}

// best is the style among those keep accepts that fits hints best, and its
// fitness; ties go to the first registered.
func (r *Registry[M]) best(hints textlayout.TextHints, keep func(Style[M]) bool) (Style[M], Fitness) {
	var best Style[M]
	var bestFit Fitness
	for _, s := range r.styles {
		if !keep(s) {
			continue
		}
		if f := s.Supports(hints); best == nil || f > bestFit {
			best, bestFit = s, f
		}
	}
	return best, bestFit
}
