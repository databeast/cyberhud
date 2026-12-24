package styles

import (
	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/gpio_control/source"
)

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p:  Params{BuildFn: monoSlow800x480Build, Decor: border.On("sharp")},
}

// monoSlow800x480Build is the 800x480 1-bit slow panel: the list, inside a
// sharp border frame.
func monoSlow800x480Build(data source.Data, ctx style.StyleContext, d def) style.ViewData {
	vd := rowsBuild(data, ctx, true)
	// Per-style additions go here.
	return vd
}
