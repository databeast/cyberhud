package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoFast128x296Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296},
}

var MonoFast296x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128},
}

var GrayscaleSlow128x296Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
}

var GrayscaleSlow296x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
}

var GrayscaleFast128x296Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296},
}

var GrayscaleFast296x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128},
}

var MonoSlow128x296Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296},
}

var ColorSlow128x296Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
}

var ColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
}

var ColorFast128x296Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296},
}

var ColorFast296x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128},
}

// The "map" sub-style of each panel above (and of mono-slow-296x128, declared
// in styles_400x300.go): the header as a board map.
var (
	MonoFast128x296MapStyle      = mapOf(MonoFast128x296Style)
	MonoFast296x128MapStyle      = mapOf(MonoFast296x128Style)
	GrayscaleSlow128x296MapStyle = mapOf(GrayscaleSlow128x296Style)
	GrayscaleSlow296x128MapStyle = mapOf(GrayscaleSlow296x128Style)
	GrayscaleFast128x296MapStyle = mapOf(GrayscaleFast128x296Style)
	GrayscaleFast296x128MapStyle = mapOf(GrayscaleFast296x128Style)
	MonoSlow128x296MapStyle      = mapOf(MonoSlow128x296Style)
	MonoSlow296x128MapStyle      = mapOf(MonoSlow296x128Style)
	ColorSlow128x296MapStyle     = mapOf(ColorSlow128x296Style)
	ColorSlow296x128MapStyle     = mapOf(ColorSlow296x128Style)
	ColorFast128x296MapStyle     = mapOf(ColorFast128x296Style)
	ColorFast296x128MapStyle     = mapOf(ColorFast296x128Style)
)

// The "buses" sub-style of each panel above (and of mono-slow-296x128):
// each bus in detail.
var (
	MonoFast128x296BusesStyle      = busesOf(MonoFast128x296Style)
	MonoFast296x128BusesStyle      = busesOf(MonoFast296x128Style)
	GrayscaleSlow128x296BusesStyle = busesOf(GrayscaleSlow128x296Style)
	GrayscaleSlow296x128BusesStyle = busesOf(GrayscaleSlow296x128Style)
	GrayscaleFast128x296BusesStyle = busesOf(GrayscaleFast128x296Style)
	GrayscaleFast296x128BusesStyle = busesOf(GrayscaleFast296x128Style)
	MonoSlow128x296BusesStyle      = busesOf(MonoSlow128x296Style)
	MonoSlow296x128BusesStyle      = busesOf(MonoSlow296x128Style)
	ColorSlow128x296BusesStyle     = busesOf(ColorSlow128x296Style)
	ColorSlow296x128BusesStyle     = busesOf(ColorSlow296x128Style)
	ColorFast128x296BusesStyle     = busesOf(ColorFast128x296Style)
	ColorFast296x128BusesStyle     = busesOf(ColorFast296x128Style)
)

// The "panel" sub-style of each panel above (and of mono-slow-296x128): the
// display's own pins.
var (
	MonoFast128x296PanelStyle      = panelOf(MonoFast128x296Style)
	MonoFast296x128PanelStyle      = panelOf(MonoFast296x128Style)
	GrayscaleSlow128x296PanelStyle = panelOf(GrayscaleSlow128x296Style)
	GrayscaleSlow296x128PanelStyle = panelOf(GrayscaleSlow296x128Style)
	GrayscaleFast128x296PanelStyle = panelOf(GrayscaleFast128x296Style)
	GrayscaleFast296x128PanelStyle = panelOf(GrayscaleFast296x128Style)
	MonoSlow128x296PanelStyle      = panelOf(MonoSlow128x296Style)
	MonoSlow296x128PanelStyle      = panelOf(MonoSlow296x128Style)
	ColorSlow128x296PanelStyle     = panelOf(ColorSlow128x296Style)
	ColorSlow296x128PanelStyle     = panelOf(ColorSlow296x128Style)
	ColorFast128x296PanelStyle     = panelOf(ColorFast128x296Style)
	ColorFast296x128PanelStyle     = panelOf(ColorFast296x128Style)
)
