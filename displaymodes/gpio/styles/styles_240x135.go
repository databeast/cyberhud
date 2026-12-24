package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow240x135Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135},
}

var MonoSlow135x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240},
}

var MonoFast240x135Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 135},
}

var MonoFast135x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240},
}

var GrayscaleSlow135x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240},
}

var GrayscaleSlow240x135Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135},
}

var GrayscaleFast240x135Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
}

var GrayscaleFast135x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
}

var ColorSlow135x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240},
}

var ColorSlow240x135Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135},
}

var ColorStyle240x135 = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135},
}

var ColorStyle135x240 = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240},
}

// The "map" sub-style of each panel above: the header as a board map.
var (
	MonoSlow240x135MapStyle      = mapOf(MonoSlow240x135Style)
	MonoSlow135x240MapStyle      = mapOf(MonoSlow135x240Style)
	MonoFast240x135MapStyle      = mapOf(MonoFast240x135Style)
	MonoFast135x240MapStyle      = mapOf(MonoFast135x240Style)
	GrayscaleSlow135x240MapStyle = mapOf(GrayscaleSlow135x240Style)
	GrayscaleSlow240x135MapStyle = mapOf(GrayscaleSlow240x135Style)
	GrayscaleFast240x135MapStyle = mapOf(GrayscaleFast240x135Style)
	GrayscaleFast135x240MapStyle = mapOf(GrayscaleFast135x240Style)
	ColorSlow135x240MapStyle     = mapOf(ColorSlow135x240Style)
	ColorSlow240x135MapStyle     = mapOf(ColorSlow240x135Style)
	ColorStyle240x135Map         = mapOf(ColorStyle240x135)
	ColorStyle135x240Map         = mapOf(ColorStyle135x240)
)

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoSlow240x135BusesStyle      = busesOf(MonoSlow240x135Style)
	MonoSlow135x240BusesStyle      = busesOf(MonoSlow135x240Style)
	MonoFast240x135BusesStyle      = busesOf(MonoFast240x135Style)
	MonoFast135x240BusesStyle      = busesOf(MonoFast135x240Style)
	GrayscaleSlow135x240BusesStyle = busesOf(GrayscaleSlow135x240Style)
	GrayscaleSlow240x135BusesStyle = busesOf(GrayscaleSlow240x135Style)
	GrayscaleFast240x135BusesStyle = busesOf(GrayscaleFast240x135Style)
	GrayscaleFast135x240BusesStyle = busesOf(GrayscaleFast135x240Style)
	ColorSlow135x240BusesStyle     = busesOf(ColorSlow135x240Style)
	ColorSlow240x135BusesStyle     = busesOf(ColorSlow240x135Style)
	ColorStyle240x135Buses         = busesOf(ColorStyle240x135)
	ColorStyle135x240Buses         = busesOf(ColorStyle135x240)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoSlow240x135PanelStyle      = panelOf(MonoSlow240x135Style)
	MonoSlow135x240PanelStyle      = panelOf(MonoSlow135x240Style)
	MonoFast240x135PanelStyle      = panelOf(MonoFast240x135Style)
	MonoFast135x240PanelStyle      = panelOf(MonoFast135x240Style)
	GrayscaleSlow135x240PanelStyle = panelOf(GrayscaleSlow135x240Style)
	GrayscaleSlow240x135PanelStyle = panelOf(GrayscaleSlow240x135Style)
	GrayscaleFast240x135PanelStyle = panelOf(GrayscaleFast240x135Style)
	GrayscaleFast135x240PanelStyle = panelOf(GrayscaleFast135x240Style)
	ColorSlow135x240PanelStyle     = panelOf(ColorSlow135x240Style)
	ColorSlow240x135PanelStyle     = panelOf(ColorSlow240x135Style)
	ColorStyle240x135Panel         = panelOf(ColorStyle240x135)
	ColorStyle135x240Panel         = panelOf(ColorStyle135x240)
)
