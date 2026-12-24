package styles

// Core layout assembly for clock styles.
//
// Every per-resolution style in this package is declared as a `styleDef`
// value in its styles_WxH.go file: its identity (capability, size and any
// sub-style, from which its name and requirements both come) and a Params
// block of hand-tweakable knobs. The def's Build method assembles the shared
// core layout, adjusted by those Params.
//
// To hand-tweak the clock for a specific display (surface/panel combo), edit
// that resolution's Params — or set Params.BuildFn for a fully bespoke layout
// (see MonoSlow800x480Style's mono-slow poster; its file is styles_800x480.go).

import (
	"image/color"
	"time"

	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/displaymodes/clock/source"
)

// clockPaddingPct is the percentage inset the clock layouts use: the padding
// the rows are solved with, which the TextBlock carries to the renderer.
//
// Zero means the clock uses the full panel; the framework's border frame is an
// overlay at the panel edge rather than a layout inset.
const clockPaddingPct = 0

// Toggle is a tri-state override: Auto defers to the layout's default rule.
type Toggle int8

const (
	Auto Toggle = iota
	On
	Off
)

// enabled resolves a Toggle against the layout's default for that knob.
func (t Toggle) enabled(auto bool) bool {
	switch t {
	case On:
		return true
	case Off:
		return false
	default:
		return auto
	}
}

// Params holds the hand-tweakable knobs for a single per-resolution style.
// The zero value produces the adaptive core layout unchanged.
type Params struct {
	// Tier overrides the font tier. Empty = auto (adaptive layout picks by
	// panel height via selectTier; fast layout uses TierNormal).
	Tier tiercatalog.Tier

	// Date and Weekday control secondary-row inclusion. Auto derives from
	// policy (adaptive layout) or panel-height thresholds (fast layout).
	Date    Toggle
	Weekday Toggle

	// Fast selects the fast-panel layout: threshold-driven rows and a fixed tier.
	Fast bool

	// Color enables the accent color scheme on the fast layout
	// (accent time row, dimmed secondary rows).
	Color bool

	// BuildFn, when set, replaces the core layout entirely for this style.
	BuildFn func(v source.View, ctx style.StyleContext, d styleDef) style.ViewData

	// Nixie draws the clock in nixie tubes (nixieBuild) instead of text. Fast
	// still selects the fast layout's thresholds for the rows below the tubes,
	// and the plain layout the style falls back to where tubes do not fit.
	Nixie bool

	// Cadence is the render interval for styles that animate between whole
	// seconds (the odometer's rolling wheels). Zero renders once per second.
	Cadence time.Duration

	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge.
	Decor decorations.Defaults
}

// styleDef is the declaration form of a clock style: its identity and its
// layout tweaks. It implements style.Style[source.View].
type styleDef struct {
	id style.ID
	p  Params
}

var _ style.Style[source.View] = styleDef{}

func (d styleDef) ID() style.ID { return d.id }

// DecorationDefaults implements style.DecorationDefaulter.
func (d styleDef) DecorationDefaults() decorations.Defaults { return d.p.Decor }

func (d styleDef) Requirements() style.SurfaceRequirements {
	return style.SurfaceRequirements{MinWidth: d.id.W, MinHeight: d.id.H, Capability: d.id.Cap}
}

func (d styleDef) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d styleDef) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(v, ctx, d)
	}
	if d.p.Nixie {
		return nixieBuild(v, ctx, d)
	}
	if d.p.Fast {
		return fastBuild(v, ctx, d)
	}
	return adaptiveBuild(v, ctx, d)
}

// clockRow is one row of a clock layout before it is laid out.
type clockRow struct {
	text string
	tier tiercatalog.Tier
}

// clockRows is the time row in the primary tier, then the date and weekday
// rows (when shown) in the secondary.
func clockRows(timeText string, v source.View, primary tiercatalog.Tier, showDate, showWeekday bool) []clockRow {
	sec := secondaryTier(primary)
	rows := []clockRow{{text: timeText, tier: primary}}
	if showDate {
		rows = append(rows, clockRow{text: v.Date, tier: sec})
	}
	if showWeekday {
		rows = append(rows, clockRow{text: v.Weekday, tier: sec})
	}
	return rows
}

// layoutClockRows lays the rows out centred, each in its own tier's face.
// With an accent, the time row takes it and the rest a dimmed version.
func layoutClockRows(ctx style.StyleContext, rows []clockRow, accent *color.RGBA) style.TextBlock {
	specs := make([]style.RowSpec, len(rows))
	for i, r := range rows {
		specs[i] = style.RowSpec{Text: r.text, Font: ctx.Metrics(r.tier)}
		if accent != nil {
			if i == 0 {
				specs[i].Color = *accent
			} else {
				specs[i].Color = sharedcolor.Dim(*accent)
			}
		}
	}
	return ctx.LayoutRows(clockPaddingPct, specs)
}

// adaptiveBuild is the core clock layout for policy-driven, mostly-static
// panels (slow refresh, and generic fallbacks). Rows follow policy,
// the font tier scales with panel height, and colors engage only when the
// panel capability and policy allow.
func adaptiveBuild(v source.View, ctx style.StyleContext, d styleDef) style.ViewData {
	hints := ctx.Hints()
	bridge := ctx.Layout(clockPaddingPct)

	showDate := d.p.Date.enabled(v.ShowDate) && v.Date != ""
	showWeekday := d.p.Weekday.enabled(v.ShowWeekday) && v.Weekday != ""

	primaryTier := d.p.Tier
	if primaryTier == "" {
		primaryTier = selectTier(ctx, hints.PixelHeight, stackedRows(showDate, showWeekday))
	}

	var accent *color.RGBA
	if ctx.Cap() >= style.ColorSlow && v.Colored {
		accent = &v.Accent
	}
	vd := style.ViewData{Text: layoutClockRows(ctx, clockRows(v.Time, v, primaryTier, showDate, showWeekday), accent)}
	modekit.GuardEmptyItems(&vd)

	reqs := style.SurfaceRequirements{
		MinWidth:   hints.PixelWidth,
		MinHeight:  hints.PixelHeight,
		Capability: ctx.Cap(),
	}
	appendClockWidgets(&vd, bridge, hints, v, reqs)

	return vd
}

// fastBuild is the core clock layout for fast-refresh TFT/OLED panels.
// Secondary rows engage by panel-height threshold (date at ≥64px, weekday at
// ≥96px) and the font tier is fixed.
func fastBuild(v source.View, ctx style.StyleContext, d styleDef) style.ViewData {
	hints := ctx.Hints()
	bridge := ctx.Layout(clockPaddingPct)

	primaryTier := d.p.Tier
	if primaryTier == "" {
		primaryTier = tiercatalog.TierNormal
	}
	showDate := d.p.Date.enabled(d.id.H >= 64) && v.Date != ""
	showWeekday := d.p.Weekday.enabled(d.id.H >= 96) && v.Weekday != ""

	var accent *color.RGBA
	if d.p.Color {
		accent = &v.Accent
	}
	vd := style.ViewData{Text: layoutClockRows(ctx, clockRows(v.Time, v, primaryTier, showDate, showWeekday), accent)}

	appendClockWidgets(&vd, bridge, hints, v, d.Requirements())

	return vd
}
