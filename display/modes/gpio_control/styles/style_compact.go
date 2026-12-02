package styles

import (
	"github.com/databeast/cyberhud/display/modes/gpio_control/source"
	"github.com/databeast/cyberhud/display/style"
)

var CompactStyle = def{
	name: "compact",
	reqs: style.SurfaceRequirements{
		MinWidth:        0,
		MinHeight:       0,
		PreferredWidth:  0,
		PreferredHeight: 0,
		Capability:      style.MonoSlow,
	},
	p: Params{BuildFn: compactBuild},
}

func compactBuild(snapshot source.Data, _ source.Policy, ctx style.StyleContext, d def) style.ViewData {
	bridge := ctx.Layout(0)

	pins := snapshot.Pins

	items := source.BuildItems(pins)
	colors := BuildColors(pins)

	if len(pins) == 0 {
		return style.ViewData{
			Items:  items,
			Colors: colors,
		}
	}

	// Build LED sprites using bridge metrics.
	m := ctx.DefaultMetrics()
	sprites := BuildSprites(pins, bridge, m)

	// Pin rows share one font (the LED sprites are cell-aligned to it), so a row
	// wider than the panel is clipped exactly at the edge: exact pixel width,
	// whole runes, no ellipsis (tofu on the bitmap fonts).
	if cw := bridge.AvailableContentWidth(); cw > 0 && m.Usable() {
		for i, item := range items {
			items[i] = m.Clip(item, cw)
		}
	}

	// Limit visible rows to MaxVisibleRows.
	maxRows := bridge.MaxVisibleRows(m)
	if maxRows > 0 && len(items) > maxRows {
		items = items[:maxRows]
		if len(colors) > maxRows {
			colors = colors[:maxRows]
		}
	}

	return style.ViewData{
		Items:   items,
		Colors:  colors,
		Sprites: sprites,
		
	}
}
