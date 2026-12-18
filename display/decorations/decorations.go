// Package decorations is the shared machinery for mode-universal visual
// features, such as the border frame and the wallpaper. Every display mode
// supports every decoration, configured through the same keys on every mode
// and drawn by the framework rather than by modes.
//
// A decoration is a Feature: a table of key Specs and a fully resolved
// settings type. The Feature provides everything else: validation, the per-mode
// store, layered resolution, option metadata, persistence, and registration
// into the command and catalog layers.
//
// # Layered settings
//
// Each key resolves independently, first match wins:
//
//  1. the value the user set explicitly for the mode
//  2. the active style's default
//  3. the mode's default
//  4. the decoration's global default
//
// Every key accepts "auto", which clears the explicit value and lets the
// display mode decide. Only explicit values are persisted, so a style or mode
// can change its defaults later without them having been frozen into anyone's
// config.
package decorations

import (
	"fmt"
	"image/color"
	"strings"

	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Key is a decoration policy key, e.g. "border_theme".
type Key string

// Auto is the value that clears an explicit setting, letting the display mode
// decide. Every key accepts it.
const Auto = "auto"

// Values is a sparse set of key values in canonical form. A key that is
// absent is not set at that layer.
type Values map[Key]string

// Panel is what a default may depend on: the panel the decoration draws on.
type Panel struct {
	Width, Height int
	Mono          bool // 1-bit panel
	Fast          bool // refreshes fast enough to animate
}

// PanelFor describes the panel a region's hints report.
func PanelFor(hints textlayout.TextHints) Panel {
	c := hints.Capability
	return Panel{
		Width:  hints.PixelWidth,
		Height: hints.PixelHeight,
		Mono:   c.Mono(),
		Fast:   c.Fast(),
	}
}

// DefaultFunc returns a mode's or style's default values for a panel. It may
// return nil to set nothing.
type DefaultFunc func(Panel) Values

// Static returns a DefaultFunc that sets the same values on every panel.
func Static(v Values) DefaultFunc {
	return func(Panel) Values {
		out := make(Values, len(v))
		for k, x := range v {
			out[k] = x
		}
		return out
	}
}

// Defaults is a style's decoration defaults, keyed by decoration name. Style
// declarations carry it as a Params field; build one with a decoration's
// helpers (border.On, ...) and combine them with Merge.
type Defaults map[string]DefaultFunc

// For returns the default for one decoration, or nil.
func (d Defaults) For(name string) DefaultFunc { return d[name] }

// Merge combines defaults for different decorations into one.
func Merge(ds ...Defaults) Defaults {
	out := Defaults{}
	for _, d := range ds {
		for k, f := range d {
			out[k] = f
		}
	}
	return out
}

// ColorName is a shared palette color name, or Accent.
type ColorName string

// Accent resolves to the accent color the active style reports in
// ViewData.Accent. Each decoration has its own color key, so two decorations
// share a color only when both are set to accent.
const Accent ColorName = "accent"

// ColorNames returns the values a color key accepts: the shared palette and
// Accent.
func ColorNames() []string {
	return append(sharedcolor.Names(), string(Accent))
}

// ParseColorName returns the color name s refers to, ignoring case and
// surrounding space: Accent or a palette name. Any other name is an error.
func ParseColorName(s string) (ColorName, error) {
	if ColorName(strings.ToLower(strings.TrimSpace(s))) == Accent {
		return Accent, nil
	}
	n, err := sharedcolor.Parse(s)
	if err != nil {
		return "", fmt.Errorf("unknown color %q; colors are [%s]", s, strings.Join(ColorNames(), ", "))
	}
	return ColorName(n), nil
}

// White is the color decorations draw in on mono panels, and for Accent when
// the style reports no accent.
var White = color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}

// ResolveColor maps a color name to RGBA. Accent takes the style's accent, or
// White when it reported none.
func ResolveColor(name ColorName, accent color.RGBA) color.RGBA {
	if name == Accent {
		if accent.A == 0 {
			return White
		}
		return accent
	}
	return sharedcolor.Name(name).RGBA()
}
