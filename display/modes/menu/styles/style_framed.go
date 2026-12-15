package styles

import (
	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/modes/menu/source"
	"github.com/databeast/cyberhud/display/style"
)

// FramedStyle is the plain menu list inside a border frame. The frame is this
// style's border default; the framework draws it.
var FramedStyle = def{
	name: "framed",
	reqs: style.SurfaceRequirements{
		MinWidth:        36, // MinCharsPerLine 6 in the narrowest font (6px advance)
		MinHeight:       32,
		PreferredWidth:  0,
		PreferredHeight: 0,
		Capability:      style.MonoSlow,
		MinRows:         2,
		MinCharsPerLine: 6,
	},
	p: Params{BuildFn: framedBuild, Decor: border.On("sharp")},
}

func framedBuild(snapshot source.MenuSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	items := snapshot.Items
	if len(items) == 0 {
		items = []string{"(no menu items)"}
	}

	return style.ViewData{
		PaddingPct: 2,
		Items:      items,
	}
}
