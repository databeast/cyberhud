package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// WiFi style declarations for 13x9 LED matrix panels (skeleton only).

var ColorFast13x9Style = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9},
	p:  Params{Fast: true, Color: true},
}
