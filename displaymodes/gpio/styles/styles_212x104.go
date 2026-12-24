package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoFast104x212Style = def{
	id: style.ID{Cap: style.MonoFast, W: 104, H: 212},
}

var MonoFast212x104Style = def{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104},
}

var GrayscaleSlow104x212Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
}

var GrayscaleSlow212x104Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
}

var GrayscaleFast104x212Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212},
}

var GrayscaleFast212x104Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104},
}

var MonoSlow212x104Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104},
}

var MonoSlow104x212Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 104, H: 212},
}

var ColorSlow104x212Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
}

var ColorSlow212x104Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
}

var ColorFast104x212Style = def{
	id: style.ID{Cap: style.ColorFast, W: 104, H: 212},
}

var ColorFast212x104Style = def{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104},
}

// The "map" sub-style of each panel above: the header as a board map.
var (
	MonoFast104x212MapStyle      = mapOf(MonoFast104x212Style)
	MonoFast212x104MapStyle      = mapOf(MonoFast212x104Style)
	GrayscaleSlow104x212MapStyle = mapOf(GrayscaleSlow104x212Style)
	GrayscaleSlow212x104MapStyle = mapOf(GrayscaleSlow212x104Style)
	GrayscaleFast104x212MapStyle = mapOf(GrayscaleFast104x212Style)
	GrayscaleFast212x104MapStyle = mapOf(GrayscaleFast212x104Style)
	MonoSlow212x104MapStyle      = mapOf(MonoSlow212x104Style)
	MonoSlow104x212MapStyle      = mapOf(MonoSlow104x212Style)
	ColorSlow104x212MapStyle     = mapOf(ColorSlow104x212Style)
	ColorSlow212x104MapStyle     = mapOf(ColorSlow212x104Style)
	ColorFast104x212MapStyle     = mapOf(ColorFast104x212Style)
	ColorFast212x104MapStyle     = mapOf(ColorFast212x104Style)
)

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoFast104x212BusesStyle      = busesOf(MonoFast104x212Style)
	MonoFast212x104BusesStyle      = busesOf(MonoFast212x104Style)
	GrayscaleSlow104x212BusesStyle = busesOf(GrayscaleSlow104x212Style)
	GrayscaleSlow212x104BusesStyle = busesOf(GrayscaleSlow212x104Style)
	GrayscaleFast104x212BusesStyle = busesOf(GrayscaleFast104x212Style)
	GrayscaleFast212x104BusesStyle = busesOf(GrayscaleFast212x104Style)
	MonoSlow212x104BusesStyle      = busesOf(MonoSlow212x104Style)
	MonoSlow104x212BusesStyle      = busesOf(MonoSlow104x212Style)
	ColorSlow104x212BusesStyle     = busesOf(ColorSlow104x212Style)
	ColorSlow212x104BusesStyle     = busesOf(ColorSlow212x104Style)
	ColorFast104x212BusesStyle     = busesOf(ColorFast104x212Style)
	ColorFast212x104BusesStyle     = busesOf(ColorFast212x104Style)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoFast104x212PanelStyle      = panelOf(MonoFast104x212Style)
	MonoFast212x104PanelStyle      = panelOf(MonoFast212x104Style)
	GrayscaleSlow104x212PanelStyle = panelOf(GrayscaleSlow104x212Style)
	GrayscaleSlow212x104PanelStyle = panelOf(GrayscaleSlow212x104Style)
	GrayscaleFast104x212PanelStyle = panelOf(GrayscaleFast104x212Style)
	GrayscaleFast212x104PanelStyle = panelOf(GrayscaleFast212x104Style)
	MonoSlow212x104PanelStyle      = panelOf(MonoSlow212x104Style)
	MonoSlow104x212PanelStyle      = panelOf(MonoSlow104x212Style)
	ColorSlow104x212PanelStyle     = panelOf(ColorSlow104x212Style)
	ColorSlow212x104PanelStyle     = panelOf(ColorSlow212x104Style)
	ColorFast104x212PanelStyle     = panelOf(ColorFast104x212Style)
	ColorFast212x104PanelStyle     = panelOf(ColorFast212x104Style)
)
