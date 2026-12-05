package style

import (
	"image"
	"time"

	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/style/layout"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/surface/tierselect"
	"github.com/databeast/cyberhud/display/wallpaper"
)

// StyleContext is the parameter for Style.Build(). It provides region
// constraints (TextHints), a pre-built LayoutBridge for backward compatibility,
// capability flags, and font catalog access. Styles that need to control their
// own layout construct a new LayoutBridge from Hints() with their own BridgeConfig.
type StyleContext struct {
	hints                    textlayout.TextHints
	catalog                  tiercatalog.Catalog
	capability               Capability
	supportsVerticalScroll   bool
	supportsHorizontalScroll bool
	frameTime                time.Time

	// Set by ResolveStyle's dispatch: the mode and the selected style's
	// decoration defaults, which the decoration accessors resolve against.
	modeID string
	decor  decorations.Defaults
}

// Border reports the border frame that will be drawn this frame, as resolved
// for this mode and style. The border is an overlay; a style that wants its
// content clear of it insets by Border().Inset() itself. A style not
// dispatched through ResolveStyle is told there is no border.
func (ctx StyleContext) Border() border.Settings {
	if ctx.modeID == "" {
		return border.Settings{}
	}
	return border.Resolve(ctx.modeID, ctx.decor.For(border.Name), decorations.PanelFor(ctx.hints))
}

// Wallpaper reports the wallpaper that will be drawn beneath this frame, as
// resolved for this mode and style. A style not dispatched through
// ResolveStyle is told there is none.
func (ctx StyleContext) Wallpaper() wallpaper.Settings {
	if ctx.modeID == "" {
		return wallpaper.Settings{Type: wallpaper.None}
	}
	return wallpaper.Resolve(ctx.modeID, ctx.decor.For(wallpaper.Name), decorations.PanelFor(ctx.hints))
}

// withDecorations returns a copy of the context resolving decorations for the
// given mode and style defaults.
func (ctx StyleContext) withDecorations(modeID string, d decorations.Defaults) StyleContext {
	ctx.modeID = modeID
	ctx.decor = d
	return ctx
}

// WithFrameTime returns a copy of the context carrying the frame's animation
// instant, taken from the hosting Region's clock.
//
// Styles are placement only and never read a clock themselves. A style whose
// output varies with time (a pulse, a sweep) reads FrameTime, so it shows the
// same instant as everything else in the frame and follows the region's speed.
func (ctx StyleContext) WithFrameTime(t time.Time) StyleContext {
	ctx.frameTime = t
	return ctx
}

// FrameTime returns the frame's animation instant, or the zero time when the
// mode supplied none. Only differences and phases are meaningful: once a region
// has run at anything but normal speed the absolute value is not wall time.
func (ctx StyleContext) FrameTime() time.Time {
	return ctx.frameTime
}

// Layout returns the encapsulated LayoutBridge for spatial queries.
// Styles that need custom padding should construct their own bridge from
// Hints() rather than relying on this pre-built one.
func (ctx StyleContext) Layout(paddingPercent int) layout.LayoutCalculator {
	return layout.NewLayoutBridge(ctx.hints, layout.BridgeConfig{PaddingPct: paddingPercent})
}

// Hints returns the region's TextHints, giving the style access to the raw
// panel constraints (dimensions, glyph metrics, capability). Styles use this
// to construct their own LayoutBridge with an appropriate BridgeConfig.
func (ctx StyleContext) Hints() textlayout.TextHints {
	return ctx.hints
}

// FontCatalog returns the encapsulated Catalog for font tier lookups.
//
// Prefer [StyleContext.Entry] for layout arithmetic. FontCatalog remains for
// styles that need catalog-level information such as MaxAdvance or Relaxed.
func (ctx StyleContext) FontCatalog() tiercatalog.Catalog {
	return ctx.catalog
}

// Entry returns the font metrics a style should lay out tier with, and cannot fail.
//
// This replaces the following block, which every tiered style used to carry:
//
//	entry, ok := ctx.FontCatalog().Get(tier)
//	if !ok {
//	    entry = tiercatalog.Entry{
//	        GlyphAdvance: hints.GlyphAdvance,
//	        RowHeight:    hints.RowHeight,
//	    }
//	}
//
// That fallback substituted textlayout's 6x10 defaults, which belong to no
// registered font, so the style measured with metrics the renderer would never
// draw with and its text landed wrong. See [tiercatalog.Catalog.Entry] for the
// full history.
//
// The returned Entry names its face in FontID. The renderer draws each row with
// exactly that face, so a style using Entry is guaranteed that the glyph advance
// it centred with is the advance actually rendered.
func (ctx StyleContext) Entry(tier tiercatalog.Tier) tiercatalog.Entry {
	return ctx.catalog.Entry(tier)
}

// Metrics returns the layout.Metrics for the given tier — the glyph advance and
// row height of the exact font the renderer will draw a row declaring that tier
// with. This is the measuring handle to pass into LayoutCalculator methods
// (CenterX, MaxChars, MaxVisibleRows, LayoutRows via RowInput.Font, ...).
//
// It is the correct-by-construction path: because the renderer resolves the same
// tier to the same catalog Entry, measuring with ctx.Metrics(tier) and emitting
// ViewData.Tiers=[tier] guarantees layout and drawing agree on one font. A style
// cannot measure with a font it is not going to draw.
func (ctx StyleContext) Metrics(tier tiercatalog.Tier) layout.Metrics {
	e := ctx.catalog.Entry(tier)
	return layout.NewMetrics(e.GlyphAdvance, e.GlyphWidth, e.RowHeight, e.FontID)
}

// FitTierOrSmallest is FitTier for rows that must always be shown: it returns the
// largest tier (no larger than ceiling) whose font renders text whole within
// widthPx, and when nothing fits returns the catalog's smallest tier so the row
// hard-clips at the panel edge instead of vanishing or being ellipsis-truncated.
//
// Use FitTier directly for sheddable rows (ok == false means drop the row); use
// this for headlines and identity fields. It never returns a tier larger than
// ceiling, so a row cannot grow past the size its style chose.
func (ctx StyleContext) FitTierOrSmallest(text string, widthPx int, ceiling tiercatalog.Tier) tiercatalog.Tier {
	if tier, ok := ctx.FitTier(text, widthPx, ceiling); ok {
		return tier
	}
	if all := ctx.catalog.Tiers(); len(all) > 0 {
		return all[0] // ascending order: smallest first
	}
	return tiercatalog.NormalizeTier(ceiling)
}

// FitTier returns the largest tier, no larger than ceiling, whose font renders
// text fully within widthPx — the "size the row down until it fits" decision,
// made against the exact per-font width (layout.Metrics.TextWidth) rather than a
// character-count estimate. ok is false when the string does not fit even at the
// smallest tier, which is the signal to drop the row rather than clip it: a
// truncated "Design re..." row carries no information a glance can use.
//
// The returned tier's Metrics are what the caller must both measure and emit, so
// layout and drawing agree on the font (see [StyleContext.Metrics]). ceiling lets
// a style cap the search at the tier it chose by panel height, so a secondary row
// never renders larger than the headline.
func (ctx StyleContext) FitTier(text string, widthPx int, ceiling tiercatalog.Tier) (tiercatalog.Tier, bool) {
	tiers := ctx.catalog.Tiers() // ascending
	ceilN := tiercatalog.NormalizeTier(ceiling)
	// Walk from the ceiling downward, returning the first (largest) that fits.
	started := false
	for i := len(tiers) - 1; i >= 0; i-- {
		if !started {
			if tiers[i] != ceilN {
				continue
			}
			started = true
		}
		if ctx.Metrics(tiers[i]).Fits(text, widthPx) {
			return tiers[i], true
		}
	}
	return ceilN, false
}

// DefaultMetrics returns the Metrics of the region's baseline face (the font the
// renderer draws a row in when it declares no tier — TierNormal's resolved
// entry, which setBaselineFont uses).
//
// This is the DELIBERATE, greppable "I am laying out against the region default
// face, not a tier I declared" escape hatch. Reach for it only when a style
// genuinely emits bare rows with no Tiers/FontIDs; for anything that declares a
// tier, use Metrics(tier) so measurement is bound to the drawn font.
func (ctx StyleContext) DefaultMetrics() layout.Metrics {
	return ctx.Metrics(tiercatalog.TierNormal)
}

// Face returns the concrete font face for tier, or nil in degraded mode where no
// catalog was built for this region.
//
// Styles normally need [StyleContext.Entry] (metrics for arithmetic) rather than a
// face. Face is for styles that rasterize text themselves into a sprite instead of
// emitting rows for the renderer to draw.
//
// Never panics: unlike tierselect.Select, this routes through
// [tierselect.TrySelect], because Build is invoked during frame production.
func (ctx StyleContext) Face(family string, tier tiercatalog.Tier) font.Face {
	if ctx.catalog.PixelWidth() <= 0 {
		return nil
	}
	face, _ := tierselect.TrySelect(ctx.catalog, tierselect.Request{
		Family: family,
		Tier:   tier,
	})
	return face
}

// FitFace returns the largest face of family that renders text whole inside a
// box of the given pixel size, or nil when even the smallest does not fit.
//
// It is for text a style rasterizes into a sprite of its own size (a label on
// an LED, a hero name, a badge). Such text is not bound by the region's font
// catalog, whose every tier must fit LegibilityMinChars characters across the
// whole panel: a four-letter label in a 46px circle on an 80px panel can use a
// far larger face than that floor allows. FitFace builds a catalog for the box
// itself, with the minimum character count set to the text's length, so the
// face comes from the same tier and family selection the rest of the display
// uses, sized for where the text actually goes.
func (ctx StyleContext) FitFace(family, text string, box image.Point) font.Face {
	runes := []rune(text)
	if len(runes) == 0 || box.X <= 0 || box.Y <= 0 {
		return nil
	}
	cat, err := tiercatalog.Build(tiercatalog.Params{
		PixelWidth:  box.X,
		PixelHeight: box.Y,
		MinChars:    len(runes),
	})
	if err != nil {
		return nil // nothing registered fits this many characters in the box
	}
	tiers := cat.Tiers() // ascending
	for i := len(tiers) - 1; i >= 0; i-- {
		face, _ := tierselect.TrySelect(cat, tierselect.Request{Family: family, Tier: tiers[i]})
		if face == nil {
			continue
		}
		m := face.Metrics()
		if m.GlyphAdvance <= 0 || m.GlyphHeight > box.Y {
			continue
		}
		if (len(runes)-1)*m.GlyphAdvance+m.GlyphWidth <= box.X {
			return face
		}
	}
	return nil
}

// Cap returns the panel's hardware capability level.
func (ctx StyleContext) Cap() Capability {
	return ctx.capability
}

// VerticalScroll reports whether the panel supports vertical scrolling.
func (ctx StyleContext) VerticalScroll() bool {
	return ctx.supportsVerticalScroll
}

// HorizontalScroll reports whether the panel supports horizontal scrolling.
func (ctx StyleContext) HorizontalScroll() bool {
	return ctx.supportsHorizontalScroll
}

// NewStyleContext constructs a StyleContext from the given font Catalog, and TextHints.
func NewStyleContext(hints textlayout.TextHints) StyleContext {
	return StyleContext{
		hints:                    hints,
		catalog:                  hints.Catalog,
		capability:               Capability(hints.Capability),
		supportsVerticalScroll:   hints.SupportsVerticalScroll,
		supportsHorizontalScroll: hints.SupportsHorizontalScroll,
	}
}
