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
// buildFull — multi-row layout for panels ≥ 240×240.
//
// Rows:
//   - Row 0: Device name at TierLarge
//   - Row 1: VID:PID at TierSmall
//   - Row 2: Bus N Dev M at TierSmall
//   - Row 3: SN <serial> at TierSmall (if serial present)
//   - Row 4: Status at TierSmall
//
// Landscape panels: center each row. Portrait panels: left-align.
// Rows clamped to bridge.MaxVisibleRows().
// Text truncated per tier's available character width.
// ──────────────────────────────────────────────────────────────────────────────

func buildFull(snapshot source.Snapshot, ctx style.StyleContext) style.ViewData {
	// buildFull now delegates to the sprite-plane hero layout (hero.go): a large,
	// class-colored device-class glyph as the focal point, the device name as a
	// big title, a class accent bar, and quiet supporting detail rows. Everything
	// is composited as absolute-positioned sprites with empty ViewData.Items, so
	// the two-plane (row-text vs pixel-sprite) alignment hazard cannot occur.
	return buildHero(snapshot, ctx)
}

// ──────────────────────────────────────────────────────────────────────────────
// buildCompact — single-row layout for panels 128–239px wide.
//
// Row 0: "<device-name> <VID>:<PID>" at TierSmall, centered.
// ──────────────────────────────────────────────────────────────────────────────

func buildCompact(snapshot source.Snapshot, ctx style.StyleContext) style.ViewData {
	// Compact panels get the badge treatment: a class glyph above the name with
	// the VID:PID as a quiet sub-line, vertically centered. On short landscape
	// strips without vertical room, buildCompactBadge drops the glyph and falls
	// back to name + sub-line. This replaces the old lone condensed text line,
	// which rode in the Items plane and looked bare.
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
// buildMinimalLayout — single-row layout for panels < 128px wide.
//
// Row 0: device name at TierLarge, left-aligned.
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

// The device-name fit (largest tier whose whole name fits the width) now lives
// in the sprite builders via ctx.FitTier (hero.go); the former hand-rolled
// nameTierLadder / fitName / truncatePlain helpers were removed with it.
