package textlayout

import (
	"image"
	"log"
	"strings"

	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/surface/tierselect"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

const (
	TickerDirectionVertical = "vertical"
	TickerDirectionNone     = "none"

	LineModeTruncate = "truncate"
	LineModeClip     = "clip"
)

// TextHints describes per-display text layout and scrolling guidance.
// It is screen-level metadata, independent of chipset. Font metrics are not
// part of it: they come from the Catalog (see [TextHints.Baseline]).
type TextHints struct {
	PixelWidth  int
	PixelHeight int

	SupportsVerticalScroll   bool
	SupportsHorizontalScroll bool
	SupportsAutoScroll       bool
	PreferEventRefresh       bool

	// Capability is the panel's colour depth and refresh class. EvaluateFitness
	// uses it for compatibility checks: a style requiring a higher capability
	// than the panel provides is Unsupported.
	Capability panelcap.Capability

	DefaultTickerDirection string
	DefaultLineMode        string

	// Catalog provides tier-based font metrics for styles that need layout
	// calculations (GlyphWidth, GlyphHeight, GlyphAdvance, RowHeight per tier).
	// Styles query Catalog.Get(tier) instead of calling BestFontFor or
	// accessing fonts directly. Only [Resolve] builds it.
	Catalog tiercatalog.Catalog

	// PanelProduct is the normalized name of the active panel product
	// (e.g., "waveshare-1.3hat"). Empty string if unknown.
	PanelProduct string

	// ScreenName is the name of the specific screen within a multi-screen
	// panel product (e.g., "main"). Empty for single-screen panels.
	ScreenName string

	// Pixels per inch. Zero means "PPI unknown."
	PPI float64
}

// Baseline returns the metrics of the catalog's normal tier: the body-text
// face of the region, which the renderer also draws rows with when a row
// names no font. A zero catalog yields the default face's metrics.
func (h TextHints) Baseline() tiercatalog.Entry {
	return h.Catalog.Entry(tiercatalog.TierNormal)
}

// HintSpec is what [Resolve] needs: the region's size and pixel density, and
// the base hints carrying the panel's capability and scrolling flags.
type HintSpec struct {
	Width, Height int
	PPI           float64
	Base          TextHints
}

// DefaultBase is the base hints for a target that reports none: the SH1106
// OLED's, mono with fast refresh (Capability MonoFast) and full scrolling.
func DefaultBase() TextHints {
	return TextHints{
		SupportsVerticalScroll:   true,
		SupportsHorizontalScroll: true,
		SupportsAutoScroll:       true,
		Capability:               panelcap.MonoFast,
		DefaultTickerDirection:   TickerDirectionVertical,
		DefaultLineMode:          LineModeTruncate,
	}
}

// Resolve returns the hints for a region of spec's size and density: spec's
// base with the size, PPI and line defaults filled in, and the region's tier
// catalog. It is the only place a catalog is built (Req 2.1).
//
// The catalog is built best-effort (AllowRelaxedMinChars): a region too narrow
// for LegibilityMinChars characters gets the true metrics of a real, narrow
// font rather than a zero catalog whose default metrics belong to no font the
// renderer draws with. Callers can consult Catalog.Relaxed.
func Resolve(spec HintSpec) TextHints {
	h := spec.Base
	h.PixelWidth, h.PixelHeight, h.PPI = spec.Width, spec.Height, spec.PPI
	if h.DefaultTickerDirection == "" {
		h.DefaultTickerDirection = TickerDirectionVertical
	}
	if h.DefaultLineMode == "" {
		h.DefaultLineMode = LineModeTruncate
	}
	h.Catalog = tiercatalog.Catalog{}
	if h.PixelWidth <= 0 || h.PixelHeight <= 0 {
		return h
	}
	cat, err := tiercatalog.Build(tiercatalog.Params{
		PixelWidth:           h.PixelWidth,
		PixelHeight:          h.PixelHeight,
		MinChars:             tiercatalog.LegibilityMinChars,
		PPI:                  h.PPI,
		AllowRelaxedMinChars: true,
	})
	if err != nil {
		// With relaxation the only failure left is an empty font registry, a
		// broken build rather than a small panel. The zero catalog still yields
		// the default face's metrics.
		log.Printf("textlayout: tiercatalog build failed for %dx%d @ %.1f PPI: %v (styles will fall back to the default face)",
			h.PixelWidth, h.PixelHeight, h.PPI, err)
		return h
	}
	h.Catalog = cat
	return h
}

// BoundsProvider is the minimal interface needed to resolve text hints from a display target.
type BoundsProvider interface {
	Bounds() image.Rectangle
}

// TextHintProvider is an optional interface display targets can implement
// to report their own text layout capabilities.
type TextHintProvider interface {
	TextHints() TextHints
}

// ResolveTextHints returns the hints for a whole target: its own base hints
// when hintFn reports them, otherwise [DefaultBase], resolved at the target's
// size.
func ResolveTextHints(target BoundsProvider, hintFn ...func() TextHints) TextHints {
	bounds := image.Rect(0, 0, 240, 240)
	if target != nil {
		bounds = target.Bounds()
	}
	base := DefaultBase()
	if target != nil && len(hintFn) > 0 && hintFn[0] != nil {
		base = hintFn[0]()
	}
	return Resolve(HintSpec{Width: bounds.Dx(), Height: bounds.Dy(), PPI: base.PPI, Base: base})
}

// DefaultTextHints returns [DefaultBase] resolved at bounds' size, with no
// known pixel density.
func DefaultTextHints(bounds image.Rectangle) TextHints {
	return Resolve(HintSpec{Width: bounds.Dx(), Height: bounds.Dy(), Base: DefaultBase()})
}

// TruncateASCII shortens s to at most max runes with a renderable marker: if
// the trimmed result is longer it returns the leading runes followed by
// "...", for a total of exactly max runes. Use it only where an overflow
// indicator is itself the feature (the ticker's user-selectable "truncate"
// line mode); everywhere else a clipped line carries no information and
// should instead be sized down to fit (StyleContext.FitTier) or hard-clipped
// without a marker (layout.Metrics.Clip).
//
// A max too small to hold the marker returns a plain prefix; max <= 0 returns "".
func TruncateASCII(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	const marker = "..."
	if max <= len(marker) {
		return string(runes[:max])
	}
	return string(runes[:max-len(marker)]) + marker
}

// Face returns a catalog-validated font.Face for the given family and tier.
// The face is guaranteed to satisfy GlyphAdvance ≤ maxAdvance for this panel.
// Returns nil when no catalog is available (degraded mode).
func (h TextHints) Face(family string, tier tiercatalog.Tier) font.Face {
	if h.Catalog.PixelWidth() <= 0 {
		return nil
	}
	return tierselect.Select(h.Catalog, tierselect.Request{
		Family: family,
		Tier:   tier,
	})
}

// AllFaces returns one catalog-validated face per tier (Small, Normal, Large, Fullsize)
// for the given family. Useful for diagnostic modes that enumerate available faces.
// Returns nil when no catalog is available.
func (h TextHints) AllFaces(family string) []font.Face {
	if h.Catalog.PixelWidth() <= 0 {
		return nil
	}
	tiers := h.Catalog.Tiers()
	faces := make([]font.Face, len(tiers))
	for i, tier := range tiers {
		faces[i] = tierselect.Select(h.Catalog, tierselect.Request{
			Family: family,
			Tier:   tier,
		})
	}
	return faces
}
