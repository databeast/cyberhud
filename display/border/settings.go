// Package border is the universal border frame every display mode supports: a
// decoration (see package decorations) configured through the same border_*
// keys on every mode and drawn by the framework.
//
// A mode never handles the keys or draws the frame; it can only supply
// defaults (Decoration.RegisterModeDefault, or a style's Params.Decor) and read
// whether a border is active, through StyleContext.Border, to decide whether to
// make room for it.
package border

import (
	"fmt"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modeid"
)

// Layer is where the border sits in the compositing order.
type Layer string

const (
	// Background draws the border beneath everything a style draws.
	Background Layer = "background"
	// Foreground draws the border above everything a style draws.
	Foreground Layer = "foreground"
)

// Animation is the border's motion effect.
type Animation string

const (
	AnimNone   Animation = "none"
	AnimPulse  Animation = "pulse"  // glow breathes in and out
	AnimScan   Animation = "scan"   // a highlight travels around the frame
	AnimFlash  Animation = "flash"  // corner accents flash
	AnimReveal Animation = "reveal" // the frame draws itself in, tile by tile
)

// Settings is a fully resolved border configuration.
type Settings struct {
	Enabled   bool
	Layer     Layer
	Theme     string
	Color     decorations.ColorName
	Gradient  []decorations.ColorName // two or more colors sweep around the frame; empty = off
	Glow      int                     // glow radius in pixels; 0 = off
	Inner     bool                    // second, inset border
	Accents   bool                    // corner accent tiles
	Notches   int                     // pixels between ticker notches; 0 = off
	Animation Animation
}

// innerOffset is the gap between the outer and inner border, in pixels.
const innerOffset = 4

// tileSize is the borderframe tile edge, which is also the ring's thickness.
const tileSize = 8

// Inset returns how many pixels the border occupies in from each panel edge,
// or 0 when the border is off. Modes use it to decide whether to make room.
func (s Settings) Inset() int {
	if !s.Enabled {
		return 0
	}
	if s.Inner {
		return tileSize + innerOffset + tileSize
	}
	return tileSize
}

// Fingerprint encodes every field, so any settings change forces a redraw.
func (s Settings) Fingerprint() string {
	grad := make([]string, len(s.Gradient))
	for i, c := range s.Gradient {
		grad[i] = string(c)
	}
	return fmt.Sprintf("%v|%s|%s|%s|%s|%d|%v|%v|%d|%s",
		s.Enabled, s.Layer, s.Theme, s.Color, strings.Join(grad, ","),
		s.Glow, s.Inner, s.Accents, s.Notches, s.Animation)
}

// globalDefault is the bottom layer: border off, and sensible values for every
// other key so turning the border on alone gives a plain frame.
func globalDefault() Settings {
	return Settings{
		Enabled:   false,
		Layer:     Background,
		Theme:     "sharp",
		Color:     "white",
		Animation: AnimNone,
	}
}

// Resolve returns a mode's effective border on a panel; see
// decorations.Feature.Resolve.
func Resolve(modeID modeid.ID, styleDefault decorations.DefaultFunc, panel decorations.Panel) Settings {
	return Decoration.Resolve(modeID, styleDefault, panel)
}

// Register registers the border's keys with the command and policy
// plumbing. The composition root (displaymodes/all) calls it, and registers
// TickFloor with modeapi.RegisterTickFloor.
func Register() { Decoration.Register() }

// Animated reports whether the border moves: it is on and has an animation.
func (s Settings) Animated() bool {
	return s.Enabled && s.Animation != AnimNone && s.Animation != ""
}

// frameTick is the render interval a mode gets while its border animates,
// the same 33 ms the animated modes run at.
const frameTick = 33 * time.Millisecond

// TickFloor is the render interval a mode needs for its border on a fast or
// slow panel: the animation rate when the border animates and the panel is
// fast, so a mode that otherwise redraws rarely still shows the animation
// smoothly, and zero otherwise. Slow panels never animate the border.
func TickFloor(modeID string, fast bool) time.Duration {
	if fast && Resolve(modeid.ID(modeID), nil, decorations.Panel{Fast: true}).Animated() {
		return frameTick
	}
	return 0
}

// On is the style default for a style whose design includes a frame: the
// border on, with the given theme. Use it as a style's Params.Decor.
func On(theme string) decorations.Defaults {
	return Decoration.Default(decorations.Static(decorations.Values{KeyEnabled: "true", KeyTheme: theme}))
}

// OnInAccent is On, drawn in the accent color the style reports.
func OnInAccent(theme string) decorations.Defaults {
	return Decoration.Default(decorations.Static(decorations.Values{
		KeyEnabled: "true", KeyTheme: theme, KeyColor: string(decorations.Accent),
	}))
}
