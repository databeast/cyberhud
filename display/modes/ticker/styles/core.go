package styles

// Core layout assembly for ticker styles.
//
// Each concrete ticker style is declared as a def value in its styles_*.go file:
// a stable name, surface requirements, and an optional Params block. The shared
// Build method below covers the fast and slow ticker bodies; Params.BuildFn is
// the escape hatch for bespoke layouts.

import (
	"github.com/databeast/cyberhud/display/decorations"

	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/ticker/source"
	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
)

// Params holds hand-tweakable knobs for a declared ticker style.
// The zero value produces the fast/shared ticker layout.
type Params struct {
	// Slow selects the slow-refresh shared layout: disable autoscroll,
	// ignore strip sprites, and mark the ViewData static.
	Slow bool

	// BuildFn, when set, replaces the shared layout entirely for this style.
	BuildFn func(source.View, style.StyleContext, def) style.ViewData

	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge.
	Decor decorations.Defaults
}

// def is the declaration form of a ticker style: its identity and layout
// tweaks. It implements style.Style[source.View].
type def struct {
	id style.ID
	p  Params
}

var _ style.Style[source.View] = def{}

func (d def) ID() style.ID { return d.id }

// DecorationDefaults implements style.DecorationDefaulter.
func (d def) DecorationDefaults() decorations.Defaults { return d.p.Decor }

func (d def) Requirements() style.SurfaceRequirements { return d.id.Requirements() }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(v, ctx, d)
	}
	if d.p.Slow {
		return slowBuild(v, ctx, d)
	}
	return fastBuild(v, ctx, d)
}

// fastBuild places the live frame, over the glow backdrop when the view asks
// for it, with the horizontally scrolling lines' sprites on top.
func fastBuild(v source.View, ctx style.StyleContext, d def) style.ViewData {
	hints := ctx.Hints()

	var sprites []widgets.Sprite
	if v.Glow {
		sprites = append(sprites, buildGlowBackground(hints.PixelWidth, hints.PixelHeight, v.Accent))
		sprites = append(sprites, buildGlowSprites(v.Live.Lines, hints, v.Live.OffsetY, v.Accent)...)
	}
	sprites = append(sprites, v.StripSprites...)

	return style.ViewData{Text: frameBlock(ctx, v.Live), Sprites: sprites, Accent: sharedcolor.AccentOf(v.Accent)}
}

// slowBuild places the settled frame.
func slowBuild(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return style.ViewData{Text: frameBlock(ctx, v.Settled), Accent: sharedcolor.AccentOf(v.Accent)}
}

// frameBlock is a formatted frame as a text block: each row in its own tier's
// font, the block at the frame's offset.
func frameBlock(ctx style.StyleContext, f source.Frame) style.TextBlock {
	texts := make([]string, len(f.Lines))
	tiers := make([]tiercatalog.Tier, len(f.Lines))
	for i, fl := range f.Lines {
		texts[i], tiers[i] = fl.Text, fl.Tier
	}
	return style.TextBlock{Rows: modekit.PlacedRows(ctx, texts, nil, tiers, nil), OffsetY: f.OffsetY}
}

// BorderInset returns the pixel inset for the current style.
// After the layout-padding-refactor, border is decorative only and does not
// affect content layout — always returns 0.
func BorderInset() int {
	return 0
}
