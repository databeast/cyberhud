package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/gpio_control/source"
)

var GridStyle = def{
	id: style.ID{Named: "grid", Cap: style.ColorSlow, W: 64, H: 64},
	p:  Params{BuildFn: gridStyleBuild},
}

// gridStyleBuild is the "grid" sub-style: a mark and number per pin, a frame
// round the cursor.
func gridStyleBuild(data source.Data, ctx style.StyleContext, d def) style.ViewData {
	return gridBuild(data, ctx)
}
