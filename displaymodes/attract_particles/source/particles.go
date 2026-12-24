package source

import "image/color"

// ParticleCount is the particle count for a panel and density:
// clamp(area/512 * density, 4, 200).
func ParticleCount(width, height int, density float64) int {
	return min(max(int(float64(width*height)/512.0*density), 4), 200)
}

// HueToRGB converts an HSV hue (0-1) to an RGB color with full saturation and value.
func HueToRGB(hue float64) color.RGBA {
	h := hue * 6.0
	sector := int(h) % 6
	f := h - float64(int(h))
	var r, g, b float64
	switch sector {
	case 0:
		r, g, b = 1, f, 0
	case 1:
		r, g, b = 1-f, 1, 0
	case 2:
		r, g, b = 0, 1, f
	case 3:
		r, g, b = 0, 1-f, 1
	case 4:
		r, g, b = f, 0, 1
	case 5:
		r, g, b = 1, 0, 1-f
	}
	return color.RGBA{R: uint8(r * 255), G: uint8(g * 255), B: uint8(b * 255), A: 255}
}
