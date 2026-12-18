// Package color provides shared color primitives for all display modes.
//
// It exposes a named accent palette, lookup functions, and color manipulation
// utilities. The package depends only on image/color from the standard library
// and imports no other cyberhud module packages.
package color

import (
	"fmt"
	"image/color"
	"math"
	"sort"
	"strings"
)

// palette is the immutable registry of accent colors.
// Concurrency safety is achieved through immutability (no writes after init).
var palette = map[string]color.RGBA{
	"cyan":    {0, 255, 255, 255},
	"green":   {0, 200, 0, 255},
	"emerald": {0, 105, 55, 255},
	"amber":   {255, 191, 0, 255},
	"red":     {255, 0, 0, 255},
	"white":   {255, 255, 255, 255},
}

// Names returns all registered palette entry names as a sorted string slice.
func Names() []string {
	names := make([]string, 0, len(palette))
	for name := range palette {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Name is a palette color name. [Parse] returns only names in the palette.
type Name string

// Parse returns the palette name s refers to, ignoring case and surrounding
// space, or an error naming the palette when s is not in it.
func Parse(s string) (Name, error) {
	n := Name(strings.ToLower(strings.TrimSpace(s)))
	if _, ok := palette[string(n)]; !ok {
		return "", fmt.Errorf("unknown color %q; colors are [%s]", s, strings.Join(Names(), ", "))
	}
	return n, nil
}

// RGBA returns the palette color, or opaque white for a name not in the
// palette.
func (n Name) RGBA() color.RGBA {
	if c, ok := palette[string(n)]; ok {
		return c
	}
	return color.RGBA{255, 255, 255, 255}
}

// Lookup returns the RGBA for a registered name, or opaque white for
// unregistered or empty names.
func Lookup(name string) color.RGBA {
	return Name(name).RGBA()
}

// Accent is a style's accent color, or no accent. The zero value is no
// accent, so an unset accent is not confused with a transparent color.
type Accent struct {
	c   color.RGBA
	set bool
}

// AccentOf returns the accent c.
func AccentOf(c color.RGBA) Accent { return Accent{c: c, set: true} }

// Get returns the accent color and whether there is one.
func (a Accent) Get() (color.RGBA, bool) { return a.c, a.set }

// Or returns the accent color, or fallback when there is no accent.
func (a Accent) Or(fallback color.RGBA) color.RGBA {
	if a.set {
		return a.c
	}
	return fallback
}

// Lerp mixes a toward b by t, every channel including alpha, rounding to the
// nearest value. t is clamped to [0, 1].
func Lerp(a, b color.RGBA, t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	mix := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.RGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: mix(a.A, b.A)}
}

// AccentName is the value of a mode's accent setting: a palette name, or
// AccentNone for no accent color.
type AccentName string

// AccentNone is the accent setting for no accent color.
const AccentNone AccentName = "none"

// StandardAccents is the accent set most modes offer, in display order. A
// mode offering fewer declares its own subset.
var StandardAccents = []AccentName{"cyan", "green", "amber", "red", "white", AccentNone}

// RGBA is the accent's color; AccentNone and unknown names are opaque white.
func (a AccentName) RGBA() color.RGBA { return ResolveAccent(string(a)) }

// ResolveAccent maps a named accent (or "none") to its RGBA value.
// Unrecognized and "none" values resolve to opaque white {255, 255, 255, 255}.
func ResolveAccent(name string) color.RGBA {
	if name == "none" {
		return color.RGBA{255, 255, 255, 255}
	}
	return Lookup(name)
}

// Dim returns a dimmed variant: each RGB channel halved via integer division,
// alpha forced to 255.
func Dim(c color.RGBA) color.RGBA {
	return color.RGBA{
		R: c.R / 2,
		G: c.G / 2,
		B: c.B / 2,
		A: 255,
	}
}

// BinaryPalette maps boolean states to two colors.
type BinaryPalette struct {
	Active   color.RGBA
	Inactive color.RGBA
}

// NewBinaryPalette constructs a BinaryPalette from active and inactive colors.
func NewBinaryPalette(active, inactive color.RGBA) BinaryPalette {
	return BinaryPalette{Active: active, Inactive: inactive}
}

// Select returns Active when state is true, Inactive when false.
func (bp BinaryPalette) Select(state bool) color.RGBA {
	if state {
		return bp.Active
	}
	return bp.Inactive
}

// GPIOPalette is the standard HIGH/LOW color pair for GPIO pins.
var GPIOPalette = BinaryPalette{
	Active:   color.RGBA{0x00, 0xCC, 0x44, 0xFF}, // green
	Inactive: color.RGBA{0x66, 0x66, 0x66, 0xFF}, // grey
}

// BuildSlice maps a slice of boolean states through a BinaryPalette.
// Returns nil when enabled is false. Returns an empty non-nil slice when states
// is empty and enabled is true.
func BuildSlice(states []bool, palette BinaryPalette, enabled bool) []color.Color {
	if !enabled {
		return nil
	}
	result := make([]color.Color, len(states))
	for i, s := range states {
		result[i] = palette.Select(s)
	}
	return result
}
