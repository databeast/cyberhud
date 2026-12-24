package styles

import "github.com/databeast/cyberhud/display/style"

// GPIO style declarations for this panel group.
//
// These are hand-tweakable declarations over the shared layouts in core.go.

var MonoSlow480x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320},
}

var MonoSlow320x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480},
}

var MonoFast480x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320},
}

var MonoFast320x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 480},
}

var GrayscaleSlow320x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480},
}

var GrayscaleSlow480x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320},
}

var GrayscaleFast480x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
}

var GrayscaleFast320x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
}

var ColorSlow320x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480},
}

var ColorSlow480x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320},
}

var ColorStyle480x320 = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
}

var ColorStyle320x480 = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480},
}

// The "buses" sub-style of each panel above: each bus in detail.
var (
	MonoSlow480x320BusesStyle      = busesOf(MonoSlow480x320Style)
	MonoSlow320x480BusesStyle      = busesOf(MonoSlow320x480Style)
	MonoFast480x320BusesStyle      = busesOf(MonoFast480x320Style)
	MonoFast320x480BusesStyle      = busesOf(MonoFast320x480Style)
	GrayscaleSlow320x480BusesStyle = busesOf(GrayscaleSlow320x480Style)
	GrayscaleSlow480x320BusesStyle = busesOf(GrayscaleSlow480x320Style)
	GrayscaleFast480x320BusesStyle = busesOf(GrayscaleFast480x320Style)
	GrayscaleFast320x480BusesStyle = busesOf(GrayscaleFast320x480Style)
	ColorSlow320x480BusesStyle     = busesOf(ColorSlow320x480Style)
	ColorSlow480x320BusesStyle     = busesOf(ColorSlow480x320Style)
	ColorStyle480x320Buses         = busesOf(ColorStyle480x320)
	ColorStyle320x480Buses         = busesOf(ColorStyle320x480)
)

// The "panel" sub-style of each panel above: the display's own pins.
var (
	MonoSlow480x320PanelStyle      = panelOf(MonoSlow480x320Style)
	MonoSlow320x480PanelStyle      = panelOf(MonoSlow320x480Style)
	MonoFast480x320PanelStyle      = panelOf(MonoFast480x320Style)
	MonoFast320x480PanelStyle      = panelOf(MonoFast320x480Style)
	GrayscaleSlow320x480PanelStyle = panelOf(GrayscaleSlow320x480Style)
	GrayscaleSlow480x320PanelStyle = panelOf(GrayscaleSlow480x320Style)
	GrayscaleFast480x320PanelStyle = panelOf(GrayscaleFast480x320Style)
	GrayscaleFast320x480PanelStyle = panelOf(GrayscaleFast320x480Style)
	ColorSlow320x480PanelStyle     = panelOf(ColorSlow320x480Style)
	ColorSlow480x320PanelStyle     = panelOf(ColorSlow480x320Style)
	ColorStyle480x320Panel         = panelOf(ColorStyle480x320)
	ColorStyle320x480Panel         = panelOf(ColorStyle320x480)
)
