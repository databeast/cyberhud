package styles

import (
	"fmt"
	"strings"

	"github.com/databeast/cyberhud/display/modes/usb/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Params holds a style's own build function. Every style declares one: the
// plain per-panel style picks the layout its size suits (buildFullStyle at
// 240×240 and up, buildCompactStyle from 128 wide, buildMinimal below), and
// the -minimal variants pick buildMinimal.
type Params struct {
	BuildFn func(data source.Snapshot, ctx style.StyleContext, d def) style.ViewData
}

// def is the declaration form of a USB style. The snapshot is the view: usb's
// styles read no policy.
type def struct {
	id   style.ID
	need style.TextNeed
	p    Params
}

var _ style.Style[source.Snapshot] = def{}

func (d def) ID() style.ID { return d.id }

func (d def) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(d.need) }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(data source.Snapshot, ctx style.StyleContext) style.ViewData {
	return d.p.BuildFn(data, ctx, d)
}

// buildFullStyle is the multi-row device detail, for panels from 240×240.
func buildFullStyle(snapshot source.Snapshot, ctx style.StyleContext, _ def) style.ViewData {
	return buildFull(snapshot, ctx)
}

// buildCompactStyle is the badge, for panels from 128 wide.
func buildCompactStyle(snapshot source.Snapshot, ctx style.StyleContext, _ def) style.ViewData {
	return buildCompact(snapshot, ctx)
}

// ──────────────────────────────────────────────────────────────────────────────
// buildFull — the hero layout for panels ≥ 240×240: class glyph, device name,
// accent bar and detail rows (VID:PID, bus and device number, serial, status),
// all drawn as sprites by buildHero in hero.go.
// ──────────────────────────────────────────────────────────────────────────────

func buildFull(snapshot source.Snapshot, ctx style.StyleContext) style.ViewData {
	// buildFull delegates to the sprite-plane hero layout (hero.go): a large,
	// class-colored device-class glyph as the focal point, the device name as a
	// big title, a class accent bar, and quiet supporting detail rows. Everything
	// is composited as absolute-positioned sprites with empty ViewData.Text.Rows, so
	// the two-plane (row-text vs pixel-sprite) alignment hazard cannot occur.
	return buildHero(snapshot, ctx)
}

// ──────────────────────────────────────────────────────────────────────────────
// buildCompact — the badge layout for panels 128–239px wide: class glyph over
// the device name, with "<VID>:<PID>" as a sub-line.
// ──────────────────────────────────────────────────────────────────────────────

func buildCompact(snapshot source.Snapshot, ctx style.StyleContext) style.ViewData {
	// Compact panels get the badge treatment: a class glyph above the name with
	// the VID:PID as a quiet sub-line, vertically centered. On short landscape
	// strips without vertical room, buildCompactBadge drops the glyph and falls
	// back to name + sub-line. A lone condensed text line would ride in the
	// text-row plane and look bare.
	if !snapshot.HasLast {
		return buildCompactBadge(snapshot, ctx, "Waiting for USB...", "")
	}
	name := coreDisplayName(snapshot.Device)
	sub := fmt.Sprintf("%s:%s", snapshot.Device.VendorID, snapshot.Device.ProductID)
	return buildCompactBadge(snapshot, ctx, name, sub)
}

// buildMinimal is the BuildFn-compatible wrapper for buildMinimalLayout.
// It delegates to the 3-arg layout function, ignoring the def parameter.
func buildMinimal(snapshot source.Snapshot, ctx style.StyleContext, _ def) style.ViewData {
	return buildMinimalLayout(snapshot, ctx)
}

// ──────────────────────────────────────────────────────────────────────────────
// buildMinimalLayout — the badge layout for panels < 128px wide: class glyph
// over the device name, with no sub-line.
// ──────────────────────────────────────────────────────────────────────────────

func buildMinimalLayout(snapshot source.Snapshot, ctx style.StyleContext) style.ViewData {
	// Minimal panels are narrow but TALL (width < 128, height ≥ 128): a lone
	// centered name floated in a mostly-empty strip and read as "failed to load".
	// Give them the class glyph stacked above the name — it fills the vertical
	// void and still delivers device-type recognition. buildCompactBadge drops
	// the glyph automatically if a given panel lacks the vertical room.
	if !snapshot.HasLast {
		return buildCompactBadge(snapshot, ctx, "Waiting for USB...", "")
	}
	return buildCompactBadge(snapshot, ctx, coreDisplayName(snapshot.Device), "")
}

// ──────────────────────────────────────────────────────────────────────────────
// Core helpers — used by the adaptive layout functions above.
// ──────────────────────────────────────────────────────────────────────────────

// coreDisplayName returns the device name for rendering. Prefers Product,
// then Manufacturer, then a generic fallback.
func coreDisplayName(info source.DeviceInfo) string {
	name := strings.TrimSpace(info.Product)
	if name != "" {
		return name
	}
	name = strings.TrimSpace(info.Manufacturer)
	if name != "" {
		return name
	}
	return "Unknown USB Device"
}

// coreSafeValue returns v trimmed of whitespace, or fallback if v is empty.
func coreSafeValue(v, fallback string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return fallback
	}
	return v
}

// The device-name fit (largest tier whose whole name fits the width) lives in
// the sprite builders via ctx.FitTier (hero.go).
