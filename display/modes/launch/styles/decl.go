package styles

import (
	"fmt"

	"github.com/databeast/cyberhud/display/style"
)

// stamp builds a launch style declaration: the canonical "<prefix>-WxH" name,
// the surface requirements for this panel (the two-row / eight-char floor), and
// the engine Params.
func stamp(prefix string, w, h int, cap style.Capability, p Params) def {
	return def{
		name: fmt.Sprintf("%s-%dx%d", prefix, w, h),
		reqs: style.SurfaceRequirements{
			MinWidth:        w,
			MinHeight:       h,
			Capability:      cap,
			MinRows:         2,
			MinCharsPerLine: 8,
		},
		p: p,
	}
}

func monoSlowStyle(w, h int) def { return stamp("mono-slow", w, h, style.MonoSlow, Params{}) }
func grayscaleSlowStyle(w, h int) def {
	return stamp("grayscale-slow", w, h, style.GrayscaleSlow, Params{})
}
func colorSlowStyle(w, h int) def {
	return stamp("color-slow", w, h, style.ColorSlow, Params{Color: true})
}
func monoFastStyle(w, h int) def { return stamp("mono-fast", w, h, style.MonoFast, Params{}) }
func grayscaleFastStyle(w, h int) def {
	return stamp("grayscale-fast", w, h, style.GrayscaleFast, Params{})
}
func colorFastStyle(w, h int) def {
	return stamp("color-fast", w, h, style.ColorFast, Params{Color: true})
}
