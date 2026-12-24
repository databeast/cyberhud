package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow240x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240},
}

var MonoFast240x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240},
}

var GrayscaleSlow240x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240},
}

var GrayscaleFast240x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
}

var ColorSlow240x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240},
}

var ColorStyle240x240 = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
}

// The "map" sub-style of each panel above: the header as a board map.
var (
	MonoSlow240x240MapStyle      = mapOf(MonoSlow240x240Style)
	MonoFast240x240MapStyle      = mapOf(MonoFast240x240Style)
	GrayscaleSlow240x240MapStyle = mapOf(GrayscaleSlow240x240Style)
	GrayscaleFast240x240MapStyle = mapOf(GrayscaleFast240x240Style)
	ColorSlow240x240MapStyle     = mapOf(ColorSlow240x240Style)
	ColorStyle240x240Map         = mapOf(ColorStyle240x240)
)

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoSlow240x240BusesStyle      = busesOf(MonoSlow240x240Style)
	MonoFast240x240BusesStyle      = busesOf(MonoFast240x240Style)
	GrayscaleSlow240x240BusesStyle = busesOf(GrayscaleSlow240x240Style)
	GrayscaleFast240x240BusesStyle = busesOf(GrayscaleFast240x240Style)
	ColorSlow240x240BusesStyle     = busesOf(ColorSlow240x240Style)
	ColorStyle240x240Buses         = busesOf(ColorStyle240x240)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoSlow240x240PanelStyle      = panelOf(MonoSlow240x240Style)
	MonoFast240x240PanelStyle      = panelOf(MonoFast240x240Style)
	GrayscaleSlow240x240PanelStyle = panelOf(GrayscaleSlow240x240Style)
	GrayscaleFast240x240PanelStyle = panelOf(GrayscaleFast240x240Style)
	ColorSlow240x240PanelStyle     = panelOf(ColorSlow240x240Style)
	ColorStyle240x240Panel         = panelOf(ColorStyle240x240)
)
