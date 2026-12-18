// Package panelcap defines Capability: what a panel can show, as one ordered
// value combining colour depth and refresh class.
//
// It imports nothing outside the standard library, so the hardware drivers,
// the panel registry and the display engine can all share the one type.
package panelcap

import "fmt"

// Capability encodes a panel's colour depth and refresh class as one ordered
// value: MonoSlow < MonoFast < GrayscaleSlow < GrayscaleFast < ColorSlow < ColorFast.
//
// The zero value is Unset, which is not a capability: it means nothing
// declared one. Valid reports false for it, and it is not mono, so code that
// forgets to set a capability cannot pass for a 1-bit panel.
type Capability int

const (
	Unset         Capability = iota // nothing declared a capability
	MonoSlow                        // 1-bit, slow refresh (e-paper mono)
	MonoFast                        // 1-bit, fast refresh (OLED mono)
	GrayscaleSlow                   // multi-level luminance, slow refresh (grayscale e-paper)
	GrayscaleFast                   // multi-level luminance, fast refresh (grayscale LED matrix)
	ColorSlow                       // RGB, slow refresh (color e-paper)
	ColorFast                       // RGB, fast refresh (color TFT)
)

// Min and Max are the lowest and highest capabilities.
const (
	Min = MonoSlow
	Max = ColorFast
)

// All lists every capability in ascending order.
var All = []Capability{MonoSlow, MonoFast, GrayscaleSlow, GrayscaleFast, ColorSlow, ColorFast}

// Depth is the per-pixel colour depth part of a Capability.
type Depth int

const (
	DepthMono1 Depth = iota + 1 // 1-bit black/white
	DepthGray                   // luminance levels, no hue
	DepthColor                  // RGB, or any output with hue
)

// String renders the depth as a short label.
func (d Depth) String() string {
	switch d {
	case DepthMono1:
		return "mono1"
	case DepthGray:
		return "gray"
	case DepthColor:
		return "color"
	default:
		return "unset"
	}
}

// Valid reports whether c is one of the declared capabilities.
func (c Capability) Valid() bool { return c >= Min && c <= Max }

// Fast reports whether a panel of this capability refreshes fast enough to
// animate. Slow panels draw a settled frame.
func (c Capability) Fast() bool {
	switch c {
	case MonoFast, GrayscaleFast, ColorFast:
		return true
	}
	return false
}

// Mono reports whether the panel shows only two levels per pixel.
func (c Capability) Mono() bool { return c == MonoSlow || c == MonoFast }

// Depth is the capability's colour depth.
func (c Capability) Depth() Depth {
	switch c {
	case MonoSlow, MonoFast:
		return DepthMono1
	case GrayscaleSlow, GrayscaleFast:
		return DepthGray
	case ColorSlow, ColorFast:
		return DepthColor
	default:
		return 0
	}
}

// Distance is how many capability tiers separate c from to.
func (c Capability) Distance(to Capability) int {
	d := int(c) - int(to)
	if d < 0 {
		d = -d
	}
	return d
}

// Span is the largest possible Distance between two capabilities.
func Span() int { return int(Max - Min) }

// Satisfies reports whether a panel of capability c meets a requirement of req.
func (c Capability) Satisfies(req Capability) bool { return c >= req }

// Lowest is the lowest valid capability in cs, or Unset when cs holds none.
func Lowest(cs ...Capability) Capability {
	low := Unset
	for _, c := range cs {
		if c.Valid() && (low == Unset || c < low) {
			low = c
		}
	}
	return low
}

// Or is c when it is valid, otherwise fallback.
func (c Capability) Or(fallback Capability) Capability {
	if c.Valid() {
		return c
	}
	return fallback
}

// String returns the kebab-case name of the capability.
func (c Capability) String() string {
	switch c {
	case MonoSlow:
		return "mono-slow"
	case MonoFast:
		return "mono-fast"
	case GrayscaleSlow:
		return "grayscale-slow"
	case GrayscaleFast:
		return "grayscale-fast"
	case ColorSlow:
		return "color-slow"
	case ColorFast:
		return "color-fast"
	case Unset:
		return "unset"
	default:
		return fmt.Sprintf("capability(%d)", int(c))
	}
}

// Parse parses a kebab-case capability name. An unrecognised name returns
// MonoSlow and an error.
func Parse(s string) (Capability, error) {
	for _, c := range All {
		if c.String() == s {
			return c, nil
		}
	}
	return MonoSlow, fmt.Errorf("unrecognized capability: %q", s)
}
