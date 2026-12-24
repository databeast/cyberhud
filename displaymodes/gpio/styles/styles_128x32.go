package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow128x32Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32},
}

var MonoSlow32x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128},
}

var MonoStyle128x32 = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
}

var MonoStyle32x128 = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128},
}

var GrayscaleSlow128x32Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32},
}

var GrayscaleFast128x32Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32},
}

var GrayscaleFast32x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128},
}

var ColorSlow128x32Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32},
}

var ColorSlow32x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128},
}

var ColorFast128x32Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32},
}

var ColorFast32x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 32, H: 128},
}

// The "map" sub-style of each panel above: the header as a board map.
var (
	MonoSlow128x32MapStyle      = mapOf(MonoSlow128x32Style)
	MonoSlow32x128MapStyle      = mapOf(MonoSlow32x128Style)
	MonoStyle128x32Map          = mapOf(MonoStyle128x32)
	MonoStyle32x128Map          = mapOf(MonoStyle32x128)
	GrayscaleSlow128x32MapStyle = mapOf(GrayscaleSlow128x32Style)
	GrayscaleFast128x32MapStyle = mapOf(GrayscaleFast128x32Style)
	GrayscaleFast32x128MapStyle = mapOf(GrayscaleFast32x128Style)
	ColorSlow128x32MapStyle     = mapOf(ColorSlow128x32Style)
	ColorSlow32x128MapStyle     = mapOf(ColorSlow32x128Style)
	ColorFast128x32MapStyle     = mapOf(ColorFast128x32Style)
	ColorFast32x128MapStyle     = mapOf(ColorFast32x128Style)
)

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoSlow128x32BusesStyle      = busesOf(MonoSlow128x32Style)
	MonoSlow32x128BusesStyle      = busesOf(MonoSlow32x128Style)
	MonoStyle128x32Buses          = busesOf(MonoStyle128x32)
	MonoStyle32x128Buses          = busesOf(MonoStyle32x128)
	GrayscaleSlow128x32BusesStyle = busesOf(GrayscaleSlow128x32Style)
	GrayscaleFast128x32BusesStyle = busesOf(GrayscaleFast128x32Style)
	GrayscaleFast32x128BusesStyle = busesOf(GrayscaleFast32x128Style)
	ColorSlow128x32BusesStyle     = busesOf(ColorSlow128x32Style)
	ColorSlow32x128BusesStyle     = busesOf(ColorSlow32x128Style)
	ColorFast128x32BusesStyle     = busesOf(ColorFast128x32Style)
	ColorFast32x128BusesStyle     = busesOf(ColorFast32x128Style)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoSlow128x32PanelStyle      = panelOf(MonoSlow128x32Style)
	MonoSlow32x128PanelStyle      = panelOf(MonoSlow32x128Style)
	MonoStyle128x32Panel          = panelOf(MonoStyle128x32)
	MonoStyle32x128Panel          = panelOf(MonoStyle32x128)
	GrayscaleSlow128x32PanelStyle = panelOf(GrayscaleSlow128x32Style)
	GrayscaleFast128x32PanelStyle = panelOf(GrayscaleFast128x32Style)
	GrayscaleFast32x128PanelStyle = panelOf(GrayscaleFast32x128Style)
	ColorSlow128x32PanelStyle     = panelOf(ColorSlow128x32Style)
	ColorSlow32x128PanelStyle     = panelOf(ColorSlow32x128Style)
	ColorFast128x32PanelStyle     = panelOf(ColorFast128x32Style)
	ColorFast32x128PanelStyle     = panelOf(ColorFast32x128Style)
)
