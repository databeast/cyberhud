package color

import "image/color"

// Load-ramp anchor colors: cool at idle, warm at moderate load, urgent near
// saturation.
var (
	loadIdle = color.RGBA{0, 200, 0, 255}
	loadMid  = color.RGBA{230, 170, 0, 255}
	loadHot  = color.RGBA{230, 40, 30, 255}
)

// LoadRamp maps a load fraction to a green→amber→red color, piecewise linear
// through amber at 0.5. Values outside [0,1] are clamped.
func LoadRamp(load float64) color.RGBA {
	switch {
	case load < 0:
		load = 0
	case load > 1:
		load = 1
	}
	if load <= 0.5 {
		return lerp(loadIdle, loadMid, load/0.5)
	}
	return lerp(loadMid, loadHot, (load-0.5)/0.5)
}

// lerp linearly interpolates a→b at t in [0,1]; alpha is forced to 255.
func lerp(a, b color.RGBA, t float64) color.RGBA {
	ch := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{R: ch(a.R, b.R), G: ch(a.G, b.G), B: ch(a.B, b.B), A: 255}
}
