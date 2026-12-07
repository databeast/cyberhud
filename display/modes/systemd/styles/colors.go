package styles

import (
	"image/color"

	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// resolveBootAccent returns the accent color for boot progress rendering.
// When bootComplete is true, returns green regardless of accent. Otherwise
// delegates to sharedcolor.ResolveAccent, which maps "none" to opaque white.
func resolveBootAccent(accent string, bootComplete bool) color.RGBA {
	if bootComplete {
		return color.RGBA{R: 0x00, G: 0xFF, B: 0x00, A: 0xFF}
	}
	return sharedcolor.ResolveAccent(accent)
}
