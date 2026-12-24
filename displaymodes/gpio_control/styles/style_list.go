package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/gpio_control/source"
)

var ListStyle = def{
	id:   style.ID{Named: "list", Cap: style.MonoSlow},
	need: style.TextNeed{Rows: 2, Chars: 8},
	p:    Params{BuildFn: listBuild},
}

// listBuild is the "list" sub-style: one row per pin, with its mark.
func listBuild(data source.Data, ctx style.StyleContext, d def) style.ViewData {
	return rowsBuild(data, ctx, true)
}
