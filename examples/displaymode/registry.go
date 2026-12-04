package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// templateRegistry holds every style in registration order: the 24
// per-resolution defs from the styles_WxH.go files, then the graphics variant.
// The first style (mono-fast-128x32) is the default selected by fitness when
// none is configured.
//
// The graphics variant is registered LAST and selected by explicit name
// (style=color-fast-240x240-graphics) so it never displaces the
// color-fast-240x240 def by fitness.
var templateRegistry = style.NewRegistry[Snapshot, Policy](
	MonoFast128x32Style, // default (first)
	MonoFast128x64Style,
	ColorFast160x80Style,
	ColorFast160x128Style,
	ColorFast240x135Style,
	ColorFast240x240Style,
	ColorFast320x240Style,
	ColorFast480x320Style,
	ColorFast800x480Style,
	MonoSlow122x250Style,
	MonoSlow176x264Style,
	MonoSlow200x200Style,
	MonoSlow212x104Style,
	MonoSlow296x128Style,
	MonoSlow400x300Style,
	MonoSlow480x800Style,
	MonoSlow800x480Style,
	GrayscaleFast160x80Style,
	GrayscaleFast160x128Style,
	GrayscaleFast240x135Style,
	GrayscaleFast240x240Style,
	GrayscaleFast320x240Style,
	GrayscaleFast480x320Style,
	GrayscaleFast800x480Style,
	ColorFast240x240GraphicsStyle,
)
