package styles

import (
	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/modes/menu/source"
	"github.com/databeast/cyberhud/display/style"
)

// FramedStyle is the plain menu list inside a border frame. The frame is this
// style's border default; the framework draws it.
var FramedStyle = def{
	// 36px wide: 6 characters in the narrowest font (6px advance).
	id:   style.ID{Named: "framed", Cap: style.MonoSlow, W: 36, H: 32},
	need: style.TextNeed{Rows: 2, Chars: 6},
	p:    Params{BuildFn: framedBuild, Decor: border.On("sharp")},
}

func framedBuild(snapshot source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	return style.ViewData{Text: listBlock(snapshot.Items, 2)}
}
