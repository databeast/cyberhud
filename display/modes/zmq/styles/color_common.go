package styles

import (
	"image/color"

	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
)

// ZMQ colour palette for the message feed. Older messages sit in a calm
// near-white; the newest message — the one most likely to matter on a live
// feed — gets a bright cyan accent so the eye lands on it. The empty/idle
// placeholder is dimmed so it recedes rather than posing as data.
var (
	colorZMQData   = color.RGBA{R: 0xC8, G: 0xC8, B: 0xC8, A: 0xFF}
	colorZMQNewest = color.RGBA{R: 0x4F, G: 0xD6, B: 0xFF, A: 0xFF}
	colorZMQIdle   = color.RGBA{R: 0x70, G: 0x70, B: 0x70, A: 0xFF}
)

// buildColorItemsOnly renders the same top-anchored message feed as
// [buildItemsOnly], then tints the rows: the newest (bottom-most) message gets
// the cyan accent, older messages a calm grey, and the empty-state placeholder a
// dim grey. Only colour profiles use it; mono/grayscale panels drop the Colors
// slice and render in their native foreground.
func buildColorItemsOnly(snap content.ZMQData, ctx style.StyleContext, cfg itemsConfig) style.ViewData {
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
	colors := colorizeRows(snap, items)

	return style.ViewData{Text: feedBlock(ctx, bridge, items, colors, offsets, resolveTier(cfg.tier), rowHeight, cfg.paddingPct)}
}

// colorizeRows tints each feed row: the empty-state placeholder is dimmed, the
// newest (last) message gets the cyan accent, and older messages are calm grey.
func colorizeRows(snap content.ZMQData, items []string) []color.Color {
	colors := make([]color.Color, len(items))
	if len(snap.Lines) == 0 {
		for i := range items {
			colors[i] = colorZMQIdle
		}
		return colors
	}
	for i := range items {
		if i == len(items)-1 {
			colors[i] = colorZMQNewest
		} else {
			colors[i] = colorZMQData
		}
	}
	return colors
}
