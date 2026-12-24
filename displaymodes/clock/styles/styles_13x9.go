package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 13x9 panels (color LED matrix).

var ColorSmall13x9Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9},
	p:  Params{Fast: true, Color: true},
}
