package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Skeleton registrations that fill per-resolution/capability gaps. They reuse
// plainBuild until bespoke layouts exist, and deliberately need no text
// minimum so tiny panels are not rejected.

func skeleton(c style.Capability, w, h int) def {
	return def{
		id: style.ID{Cap: c, W: w, H: h},
		p:  Params{BuildFn: plainBuild},
	}
}

var (
	MonoFast128x32Style  = skeleton(style.MonoFast, 128, 32)
	MonoFast128x64Style  = skeleton(style.MonoFast, 128, 64)
	MonoFast168x144Style = skeleton(style.MonoFast, 168, 144)
	MonoFast400x240Style = skeleton(style.MonoFast, 400, 240)

	GrayscaleFast15x7Style   = skeleton(style.GrayscaleFast, 15, 7)
	GrayscaleFast16x8Style   = skeleton(style.GrayscaleFast, 16, 8)
	GrayscaleFast128x64Style = skeleton(style.GrayscaleFast, 128, 64)

	ColorSlow200x200Style = skeleton(style.ColorSlow, 200, 200)

	ColorFast13x9Style    = skeleton(style.ColorFast, 13, 9)
	ColorFast128x128Style = skeleton(style.ColorFast, 128, 128)
	ColorFast128x160Style = skeleton(style.ColorFast, 128, 160)
	ColorFast160x80Style  = skeleton(style.ColorFast, 160, 80)
	ColorFast240x135Style = skeleton(style.ColorFast, 240, 135)
	ColorFast240x240Style = skeleton(style.ColorFast, 240, 240)
	ColorFast240x320Style = skeleton(style.ColorFast, 240, 320)
	ColorFast320x240Style = skeleton(style.ColorFast, 320, 240)
	ColorFast480x320Style = skeleton(style.ColorFast, 480, 320)
)
