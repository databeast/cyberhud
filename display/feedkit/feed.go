package feedkit

import (
	"image/color"
	"strings"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// Data is the snapshot a feed mode's styles draw: the buffered lines plus the
// text to show while there are none.
type Data struct {
	// Lines is the buffer snapshot, oldest first and newest last.
	Lines []string

	// EmptyText is shown while Lines is empty. A mode sets it to tell an
	// unconfigured feed ("no endpoint set") from one that is waiting for
	// messages.
	EmptyText string
}

// Palette for a color feed. Older messages sit in a calm near-white; the newest
// message, the one most likely to matter on a live feed, gets a bright accent
// so the eye lands on it. The empty placeholder is dimmed so it recedes rather
// than posing as data.
var (
	colorData   = color.RGBA{R: 0xC8, G: 0xC8, B: 0xC8, A: 0xFF}
	colorNewest = color.RGBA{R: 0x4F, G: 0xD6, B: 0xFF, A: 0xFF}
	colorIdle   = color.RGBA{R: 0x70, G: 0x70, B: 0x70, A: 0xFF}
)

// ItemsConfig tunes the feed builders for a panel profile.
//
// A feed is the messages and nothing else: no row is spent on chrome. There is
// deliberately no header, because a label naming the endpoint or topic would
// only echo configuration the user already chose, and would take the most
// prominent row (and, on large panels, most of the surface).
type ItemsConfig struct {
	// Tier is the font size the feed renders at. Small panels use a compact
	// tier to fit more lines; large panels step up so the feed fills the
	// surface and stays readable at a glance. The zero value is TierNormal.
	Tier tiercatalog.Tier
	// PaddingPct is the edge inset the style lays out against (slow panels use
	// a small inset so content clears the bezel; OLED/TFT use 0).
	PaddingPct int
}

// BuildItemsOnly is the feed layout for monochrome and grayscale styles. It
// renders the tail of the buffer (newest at the bottom), left-aligned, filling
// from the top of the content area. Color styles use [BuildColorItemsOnly],
// which tints the same rows.
func BuildItemsOnly(data Data, ctx style.StyleContext, cfg ItemsConfig) style.ViewData {
	return build(data, ctx, cfg, false)
}

// BuildColorItemsOnly renders the same feed as [BuildItemsOnly], then tints the
// rows: the newest (bottom-most) message gets the accent, older messages a calm
// grey, and the empty placeholder a dim grey. Mono and grayscale panels use
// BuildItemsOnly, which leaves the rows in the native foreground.
func BuildColorItemsOnly(data Data, ctx style.StyleContext, cfg ItemsConfig) style.ViewData {
	return build(data, ctx, cfg, true)
}

func build(data Data, ctx style.StyleContext, cfg ItemsConfig, tinted bool) style.ViewData {
	bridge := ctx.Layout(cfg.PaddingPct)

	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		return modekit.Message(ctx, "(too small)")
	}

	tier := resolveTier(cfg.Tier)
	entry := ctx.Entry(tier)
	rowHeight := entry.RowHeight
	metrics := ctx.Metrics(tier)

	maxRows := fitRowBudget(bridge.AvailableContentHeight(), rowHeight)

	wOx, _ := bridge.ContentOrigin()
	ox := int(wOx) // world pixels

	items, offsets := assembleRows(data, maxRows, metrics, bridge.AvailableContentWidth(), ox)

	var colors []color.Color
	if tinted {
		colors = colorizeRows(data, items)
	}
	return style.ViewData{Text: feedBlock(ctx, bridge, items, colors, offsets, tier, rowHeight, cfg.PaddingPct)}
}

// feedBlock is the feed's rows as a text block, top-anchored, every row in
// tier's font at rowHeight.
func feedBlock(ctx style.StyleContext, bridge layout.LayoutCalculator, items []string, colors []color.Color, offsets []style.TTYX, tier tiercatalog.Tier, rowHeight, paddingPct int) style.TextBlock {
	rowHeights := make([]int, len(items))
	tiers := make([]tiercatalog.Tier, len(items))
	for i := range items {
		rowHeights[i] = rowHeight
		tiers[i] = tier
	}
	offsetY, visible := topAnchor(bridge, rowHeights)
	rows := modekit.PlacedRows(ctx, items, colors, tiers, offsets)
	for i := range rows {
		rows[i].Height = rowHeight
	}
	return style.TextBlock{Rows: rows, OffsetY: offsetY, Visible: visible, PaddingPct: paddingPct}
}

// resolveTier returns the configured tier, defaulting to TierNormal.
func resolveTier(t tiercatalog.Tier) tiercatalog.Tier {
	if strings.TrimSpace(string(t)) == "" {
		return tiercatalog.TierNormal
	}
	return t
}

// fitRowBudget returns how many rows of the given (tier) row height fit in the
// available content height. It uses the real tier row height rather than the
// layout bridge's hint-derived default, because the two can differ: the bridge
// defaults to a 10px row when hints carry no font, while styles lay out at the
// catalog tier's actual height. Computing the budget against the height rows are
// actually drawn at keeps the item count consistent with the anchor math.
func fitRowBudget(availableHeight, rowHeight int) int {
	if rowHeight <= 0 || availableHeight <= 0 {
		return 1
	}
	return max(availableHeight/rowHeight, 1)
}

// topAnchor lays the message rows out flush from the top of the content area
// rather than vertically centred. A live feed fills downward as messages
// arrive, so top-anchoring reads as "a terminal that will fill up" instead of a
// small block stranded in the middle of the panel. Returns the vertical offset
// (zero: content origin) and the visible row count (all supplied rows, since
// the budget already fit them).
func topAnchor(bridge layout.LayoutCalculator, rowHeights []int) (offsetY layout.TTYY, visible int) {
	visible = len(rowHeights)
	// Guard against a rounding overflow of one row past the content area.
	total := 0
	for _, h := range rowHeights {
		total += h
	}
	for visible > 1 && total > bridge.AvailableContentHeight() {
		total -= rowHeights[visible-1]
		visible--
	}
	return 0, visible
}

// assembleRows produces the message rows (the tail of the buffer, newest at the
// bottom) and their per-row left-align offsets, or a single empty-state row when
// the buffer is empty.
//
// Feed lines are arbitrary message text, so a line wider than the panel is
// clipped at the panel edge, exactly like a terminal. The clip is exact
// (Metrics.Clip) and carries no ellipsis: the bitmap fonts have no U+2026
// glyph, so one would render as tofu. widthPx <= 0 or unusable metrics impose
// no clip.
func assembleRows(data Data, maxRows int, m layout.Metrics, widthPx, ox int) (items []string, offsets []style.TTYX) {
	clip := func(s string) string {
		if widthPx <= 0 || !m.Usable() {
			return s
		}
		return m.Clip(s, widthPx)
	}

	lines := data.Lines
	if len(lines) == 0 {
		items = append(items, clip(data.EmptyText))
	} else {
		if len(lines) > maxRows {
			lines = lines[len(lines)-maxRows:]
		}
		for _, raw := range lines {
			items = append(items, clip(raw))
		}
	}

	offsets = make([]style.TTYX, len(items))
	for i := range offsets {
		offsets[i] = style.TTYX(ox)
	}
	return items, offsets
}

// colorizeRows tints each feed row: the empty placeholder is dimmed, the newest
// (last) message gets the accent, and older messages are calm grey.
func colorizeRows(data Data, items []string) []color.Color {
	colors := make([]color.Color, len(items))
	for i := range items {
		switch {
		case len(data.Lines) == 0:
			colors[i] = colorIdle
		case i == len(items)-1:
			colors[i] = colorNewest
		default:
			colors[i] = colorData
		}
	}
	return colors
}
