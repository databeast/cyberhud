package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 296x128 panels (landscape).

var ColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildColorSlow296x128},
}

func buildColorSlow296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow296x128CoresBarsStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "cores-bars"},
	p:  Params{BuildFn: buildColorSlow296x128CoresBars},
}

func buildColorSlow296x128CoresBars(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, ctx, d.p)
}

var ColorSlow296x128CombinedGaugeStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "combined-gauge"},
	p:  Params{BuildFn: buildColorSlow296x128CombinedGauge},
}

func buildColorSlow296x128CombinedGauge(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, ctx, d.p)
}
