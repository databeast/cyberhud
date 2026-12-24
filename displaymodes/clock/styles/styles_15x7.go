package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 15x7 panels (grayscale LED matrix).

var GrayscaleFast15x7Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7},
	p:  Params{Fast: true},
}
