package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow128x64Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64},
}

var MonoSlow64x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
}

var MonoStyle128x64 = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64},
}

var MonoStyle64x128 = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
}

var GrayscaleSlow128x64Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64},
}

var GrayscaleSlow64x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
}

var GrayscaleFast128x64Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
}

var GrayscaleFast64x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128},
}

var ColorSlow128x64Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64},
}

var ColorSlow64x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128},
}

var ColorFast128x64Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64},
}

var ColorFast64x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 64, H: 128},
}

// The "map" sub-style of each panel above: the header as a board map.
var (
	MonoSlow128x64MapStyle      = mapOf(MonoSlow128x64Style)
	MonoSlow64x128MapStyle      = mapOf(MonoSlow64x128Style)
	MonoStyle128x64Map          = mapOf(MonoStyle128x64)
	MonoStyle64x128Map          = mapOf(MonoStyle64x128)
	GrayscaleSlow128x64MapStyle = mapOf(GrayscaleSlow128x64Style)
	GrayscaleSlow64x128MapStyle = mapOf(GrayscaleSlow64x128Style)
	GrayscaleFast128x64MapStyle = mapOf(GrayscaleFast128x64Style)
	GrayscaleFast64x128MapStyle = mapOf(GrayscaleFast64x128Style)
	ColorSlow128x64MapStyle     = mapOf(ColorSlow128x64Style)
	ColorSlow64x128MapStyle     = mapOf(ColorSlow64x128Style)
	ColorFast128x64MapStyle     = mapOf(ColorFast128x64Style)
	ColorFast64x128MapStyle     = mapOf(ColorFast64x128Style)
)

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoSlow128x64BusesStyle      = busesOf(MonoSlow128x64Style)
	MonoSlow64x128BusesStyle      = busesOf(MonoSlow64x128Style)
	MonoStyle128x64Buses          = busesOf(MonoStyle128x64)
	MonoStyle64x128Buses          = busesOf(MonoStyle64x128)
	GrayscaleSlow128x64BusesStyle = busesOf(GrayscaleSlow128x64Style)
	GrayscaleSlow64x128BusesStyle = busesOf(GrayscaleSlow64x128Style)
	GrayscaleFast128x64BusesStyle = busesOf(GrayscaleFast128x64Style)
	GrayscaleFast64x128BusesStyle = busesOf(GrayscaleFast64x128Style)
	ColorSlow128x64BusesStyle     = busesOf(ColorSlow128x64Style)
	ColorSlow64x128BusesStyle     = busesOf(ColorSlow64x128Style)
	ColorFast128x64BusesStyle     = busesOf(ColorFast128x64Style)
	ColorFast64x128BusesStyle     = busesOf(ColorFast64x128Style)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoSlow128x64PanelStyle      = panelOf(MonoSlow128x64Style)
	MonoSlow64x128PanelStyle      = panelOf(MonoSlow64x128Style)
	MonoStyle128x64Panel          = panelOf(MonoStyle128x64)
	MonoStyle64x128Panel          = panelOf(MonoStyle64x128)
	GrayscaleSlow128x64PanelStyle = panelOf(GrayscaleSlow128x64Style)
	GrayscaleSlow64x128PanelStyle = panelOf(GrayscaleSlow64x128Style)
	GrayscaleFast128x64PanelStyle = panelOf(GrayscaleFast128x64Style)
	GrayscaleFast64x128PanelStyle = panelOf(GrayscaleFast64x128Style)
	ColorSlow128x64PanelStyle     = panelOf(ColorSlow128x64Style)
	ColorSlow64x128PanelStyle     = panelOf(ColorSlow64x128Style)
	ColorFast128x64PanelStyle     = panelOf(ColorFast128x64Style)
	ColorFast64x128PanelStyle     = panelOf(ColorFast64x128Style)
)
