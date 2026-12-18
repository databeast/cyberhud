package styles

import (
	"image/color"
	"strings"

	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// itemsConfig tunes the shared message-feed builder for a given panel profile.
//
// The ZMQ mode is a pure live-message feed: the messages are the product, so no
// row is spent on chrome. There is deliberately no header — a label naming the
// socket/endpoint/topic would only echo back configuration the user already
// chose, which is reference, not information, and wastes the most prominent row
// (and, on large panels, most of the surface).
type itemsConfig struct {
	// tier is the font size the feed renders at. Small panels use a compact tier
	// to fit more log lines; large panels step up so the feed fills the surface
	// and stays readable at a glance rather than floating as a small block in a
	// void.
	tier tiercatalog.Tier
	// paddingPct is the edge inset the style lays out against (e-paper profiles
	// use a small inset so content clears the bezel; OLED/TFT use 0).
	paddingPct int
}

// buildItemsOnly is the shared message-feed layout used by every monochrome and
// grayscale ZMQ style. It renders the tail of the message buffer (newest at the
// bottom), left-aligned, filling from the top of the content area. Colour
// profiles use [buildColorItemsOnly], which layers a palette on top of this
// same structure.
func buildItemsOnly(snap content.ZMQData, ctx style.StyleContext, cfg itemsConfig) style.ViewData {
	bridge := ctx.Layout(cfg.paddingPct)

	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		return modekit.Message(ctx, "(too small)")
	}

	entry := ctx.Entry(resolveTier(cfg.tier))
	rowHeight := entry.RowHeight
	metrics := ctx.Metrics(resolveTier(cfg.tier))

	maxRows := fitRowBudget(bridge.AvailableContentHeight(), rowHeight)

	wOx, _ := bridge.ContentOrigin()
	ox := int(wOx) // world pixels

	items, offsets := assembleRows(snap, maxRows, metrics, bridge.AvailableContentWidth(), ox)

	return style.ViewData{Text: feedBlock(ctx, bridge, items, nil, offsets, resolveTier(cfg.tier), rowHeight, cfg.paddingPct)}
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
// layout bridge's hint-derived default, because the two can differ — the bridge
// defaults to a 10px row when hints carry no font, while styles lay out at the
// catalog tier's actual height. Computing the budget against the height rows are
// actually drawn at keeps the item count consistent with the anchor math.
func fitRowBudget(availableHeight, rowHeight int) int {
	if rowHeight <= 0 || availableHeight <= 0 {
		return 1
	}
	rows := availableHeight / rowHeight
	if rows < 1 {
		rows = 1
	}
	return rows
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
// the buffer is empty. Shared by the mono/grayscale and colour builders so every
// profile agrees on what rows exist.
//
// Feed lines are arbitrary message text, so a line wider than the panel is clipped
// at the panel edge, exactly like a terminal. The clip is exact (Metrics.Clip) and
// carries no ellipsis: the bitmap fonts have no U+2026 glyph, so one would render
// as tofu. widthPx <= 0 or unusable metrics impose no clip.
func assembleRows(snap content.ZMQData, maxRows int, m layout.Metrics, widthPx, ox int) (items []string, offsets []style.TTYX) {
	clip := func(s string) string {
		if widthPx <= 0 || !m.Usable() {
			return s
		}
		return m.Clip(s, widthPx)
	}

	lines := snap.Lines
	if len(lines) == 0 {
		items = append(items, clip(emptyStateText(snap)))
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

// emptyStateText returns the placeholder shown when the buffer holds no
// messages. It reflects whether the mode is configured yet — the one case where
// naming the lack of an endpoint is genuinely informational.
func emptyStateText(snap content.ZMQData) string {
	if strings.TrimSpace(snap.Endpoint) == "" {
		return "no endpoint set"
	}
	return "waiting for messages"
}
