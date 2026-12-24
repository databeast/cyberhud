package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/gpio_control/source"
)

var CompactStyle = def{
	id: style.ID{Named: "compact", Cap: style.MonoSlow},
	p:  Params{BuildFn: compactBuild},
}

// compactBuild is the "compact" sub-style: one row per pin, text only, so the
// row has the panel's whole width.
func compactBuild(data source.Data, ctx style.StyleContext, d def) style.ViewData {
	return rowsBuild(data, ctx, false)
}
