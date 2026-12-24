package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow320x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240},
}

var MonoSlow240x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320},
}

var MonoFast320x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240},
}

var MonoFast240x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320},
}

var GrayscaleSlow240x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320},
}

var GrayscaleSlow320x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240},
}

var GrayscaleFast320x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
}

var GrayscaleFast240x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320},
}

var ColorSlow240x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320},
}

var ColorSlow320x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240},
}

var ColorStyle320x240 = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
}

var ColorStyle240x320 = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320},
}

// The "map" sub-style of each panel above: the header as a board map.
var (
	MonoSlow320x240MapStyle      = mapOf(MonoSlow320x240Style)
	MonoSlow240x320MapStyle      = mapOf(MonoSlow240x320Style)
	MonoFast320x240MapStyle      = mapOf(MonoFast320x240Style)
	MonoFast240x320MapStyle      = mapOf(MonoFast240x320Style)
	GrayscaleSlow240x320MapStyle = mapOf(GrayscaleSlow240x320Style)
	GrayscaleSlow320x240MapStyle = mapOf(GrayscaleSlow320x240Style)
	GrayscaleFast320x240MapStyle = mapOf(GrayscaleFast320x240Style)
	GrayscaleFast240x320MapStyle = mapOf(GrayscaleFast240x320Style)
	ColorSlow240x320MapStyle     = mapOf(ColorSlow240x320Style)
	ColorSlow320x240MapStyle     = mapOf(ColorSlow320x240Style)
	ColorStyle320x240Map         = mapOf(ColorStyle320x240)
	ColorStyle240x320Map         = mapOf(ColorStyle240x320)
)

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoSlow320x240BusesStyle      = busesOf(MonoSlow320x240Style)
	MonoSlow240x320BusesStyle      = busesOf(MonoSlow240x320Style)
	MonoFast320x240BusesStyle      = busesOf(MonoFast320x240Style)
	MonoFast240x320BusesStyle      = busesOf(MonoFast240x320Style)
	GrayscaleSlow240x320BusesStyle = busesOf(GrayscaleSlow240x320Style)
	GrayscaleSlow320x240BusesStyle = busesOf(GrayscaleSlow320x240Style)
	GrayscaleFast320x240BusesStyle = busesOf(GrayscaleFast320x240Style)
	GrayscaleFast240x320BusesStyle = busesOf(GrayscaleFast240x320Style)
	ColorSlow240x320BusesStyle     = busesOf(ColorSlow240x320Style)
	ColorSlow320x240BusesStyle     = busesOf(ColorSlow320x240Style)
	ColorStyle320x240Buses         = busesOf(ColorStyle320x240)
	ColorStyle240x320Buses         = busesOf(ColorStyle240x320)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoSlow320x240PanelStyle      = panelOf(MonoSlow320x240Style)
	MonoSlow240x320PanelStyle      = panelOf(MonoSlow240x320Style)
	MonoFast320x240PanelStyle      = panelOf(MonoFast320x240Style)
	MonoFast240x320PanelStyle      = panelOf(MonoFast240x320Style)
	GrayscaleSlow240x320PanelStyle = panelOf(GrayscaleSlow240x320Style)
	GrayscaleSlow320x240PanelStyle = panelOf(GrayscaleSlow320x240Style)
	GrayscaleFast320x240PanelStyle = panelOf(GrayscaleFast320x240Style)
	GrayscaleFast240x320PanelStyle = panelOf(GrayscaleFast240x320Style)
	ColorSlow240x320PanelStyle     = panelOf(ColorSlow240x320Style)
	ColorSlow320x240PanelStyle     = panelOf(ColorSlow320x240Style)
	ColorStyle320x240Panel         = panelOf(ColorStyle320x240)
	ColorStyle240x320Panel         = panelOf(ColorStyle240x320)
)
