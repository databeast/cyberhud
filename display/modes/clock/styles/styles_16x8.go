package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Clock style declarations for 16x8 panels (grayscale LED matrix).

var GrayscaleFast16x8Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8},
	p:  Params{Fast: true},
}
