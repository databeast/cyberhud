package styles

import (
	"github.com/databeast/cyberhud/display/modes/gpio_control/source"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
)

var GridStyle = def{
	id: style.ID{Named: "grid", Cap: style.ColorSlow, W: 64, H: 64},
	p:  Params{BuildFn: gridBuild},
}

func gridBuild(snapshot source.Data, ctx style.StyleContext, d def) style.ViewData {
	hints := ctx.Hints()

	pins := snapshot.Pins

	items := source.BuildItems(pins)
	colors := BuildColors(pins)

	if len(pins) == 0 {
		return style.ViewData{Text: style.TextBlock{Rows: modekit.PlacedRows(ctx, items, colors, nil, nil)}}
	}

	gridSprites := BuildGridView(pins, hints, snapshot.Cursor)

	return style.ViewData{Text: style.TextBlock{Rows: modekit.PlacedRows(ctx, items, colors, nil, nil)}, Sprites: gridSprites}
}
