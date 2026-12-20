package styles

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// Gauges style declarations for 800x480 panels (landscape).

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p:  Params{LabelTier: tiercatalog.TierLarge, BuildFn: buildMonoSlow800x480},
}

func buildMonoSlow800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var GrayscaleSlow800x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	p:  Params{LabelTier: tiercatalog.TierLarge, BuildFn: buildGrayscaleSlow800x480},
}

func buildGrayscaleSlow800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var GrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	p:  Params{LabelTier: tiercatalog.TierLarge, BuildFn: buildGrayscaleFast800x480},
}

func buildGrayscaleFast800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var ColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	p:  Params{LabelTier: tiercatalog.TierLarge, BuildFn: buildColorSlow800x480},
}

func buildColorSlow800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}

var ColorFast800x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
	p:  Params{LabelTier: tiercatalog.TierLarge, BuildFn: buildColorFast800x480},
}

func buildColorFast800x480(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return gaugeBuild(v, ctx, d.p)
}
