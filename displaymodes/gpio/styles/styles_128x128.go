package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow128x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128},
}

var MonoStyle128x128 = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128},
}

var GrayscaleSlow128x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128},
}

var GrayscaleSlow32x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128},
}

var GrayscaleFast160x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
}

var GrayscaleFast128x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
}

var ColorSlow128x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128},
}

var ColorStyle128x128 = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128},
}

// The "map" sub-style of each panel above: the header as a board map.
var (
	MonoSlow128x128MapStyle      = mapOf(MonoSlow128x128Style)
	MonoStyle128x128Map          = mapOf(MonoStyle128x128)
	GrayscaleSlow128x128MapStyle = mapOf(GrayscaleSlow128x128Style)
	GrayscaleSlow32x128MapStyle  = mapOf(GrayscaleSlow32x128Style)
	GrayscaleFast160x128MapStyle = mapOf(GrayscaleFast160x128Style)
	GrayscaleFast128x128MapStyle = mapOf(GrayscaleFast128x128Style)
	ColorSlow128x128MapStyle     = mapOf(ColorSlow128x128Style)
	ColorStyle128x128Map         = mapOf(ColorStyle128x128)
)

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoSlow128x128BusesStyle      = busesOf(MonoSlow128x128Style)
	MonoStyle128x128Buses          = busesOf(MonoStyle128x128)
	GrayscaleSlow128x128BusesStyle = busesOf(GrayscaleSlow128x128Style)
	GrayscaleSlow32x128BusesStyle  = busesOf(GrayscaleSlow32x128Style)
	GrayscaleFast160x128BusesStyle = busesOf(GrayscaleFast160x128Style)
	GrayscaleFast128x128BusesStyle = busesOf(GrayscaleFast128x128Style)
	ColorSlow128x128BusesStyle     = busesOf(ColorSlow128x128Style)
	ColorStyle128x128Buses         = busesOf(ColorStyle128x128)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoSlow128x128PanelStyle      = panelOf(MonoSlow128x128Style)
	MonoStyle128x128Panel          = panelOf(MonoStyle128x128)
	GrayscaleSlow128x128PanelStyle = panelOf(GrayscaleSlow128x128Style)
	GrayscaleSlow32x128PanelStyle  = panelOf(GrayscaleSlow32x128Style)
	GrayscaleFast160x128PanelStyle = panelOf(GrayscaleFast160x128Style)
	GrayscaleFast128x128PanelStyle = panelOf(GrayscaleFast128x128Style)
	ColorSlow128x128PanelStyle     = panelOf(ColorSlow128x128Style)
	ColorStyle128x128Panel         = panelOf(ColorStyle128x128)
)
