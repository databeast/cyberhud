package texteffect

import "github.com/databeast/cyberhud/hardware/panelcap"

// FadeStyleFor is how a fade is realised on a panel of capability c. A 1-bit
// panel has no mid-level, so it dissolves through an ordered-dither mask; a
// panel with gray levels or colour blends smoothly.
func FadeStyleFor(c panelcap.Capability) FadeStyle {
	if c.Mono() {
		return Dissolve
	}
	return Blend
}
