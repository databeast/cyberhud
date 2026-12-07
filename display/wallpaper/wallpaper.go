// Package wallpaper is the universal wallpaper every display mode supports: a
// decoration (see package decorations) configured through the same
// wallpaper_* keys on every mode, and drawn by the framework at the very
// bottom of the frame, beneath a background border and everything a style
// draws.
//
// A wallpaper is one named type. The built-in types are the backdrop renders
// (grid, shimmer, gradient); a virtual type combines several renders under one
// name (grid-shimmer). Modes supply defaults (Decoration.RegisterModeDefault,
// or a style's Params.Decor) and can read whether a wallpaper is active
// through StyleContext.Wallpaper.
package wallpaper

import (
	"fmt"
	"image/color"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/widgets"
)

// Type is a wallpaper type name, e.g. "grid".
type Type string

// None is no wallpaper.
const None Type = "none"

// GradientStyle is the shape of the gradient type.
type GradientStyle string

const (
	Linear GradientStyle = "linear"
	Radial GradientStyle = "radial"
)

// Settings is a fully resolved wallpaper configuration.
type Settings struct {
	Type          Type
	Color         decorations.ColorName
	Intensity     int                     // percent of the type's tuned intensity
	Gradient      []decorations.ColorName // the gradient's colors; empty = Color fading out
	GradientStyle GradientStyle
	Angle         int  // a linear gradient's direction, degrees clockwise from 12 o'clock
	Animate       bool // drift, twinkle, and breathe on fast panels
}

// Active reports whether a wallpaper is drawn.
func (s Settings) Active() bool { return s.Type != None && s.Type != "" }

// Fingerprint encodes every field, so any settings change forces a redraw.
func (s Settings) Fingerprint() string {
	grad := make([]string, len(s.Gradient))
	for i, c := range s.Gradient {
		grad[i] = string(c)
	}
	return fmt.Sprintf("%s|%s|%d|%s|%s|%d|%v",
		s.Type, s.Color, s.Intensity, strings.Join(grad, ","), s.GradientStyle, s.Angle, s.Animate)
}

// Frame is everything a wallpaper render draws from.
type Frame struct {
	Settings Settings
	Panel    decorations.Panel
	// Color is the resolved wallpaper color, white on mono panels.
	Color color.RGBA
	// Accent is the style's reported accent, for renders that use it.
	Accent color.RGBA
	// At is the frame instant: zero on slow panels and when animation is off,
	// which every render draws as its settled frame.
	At time.Time
	// Dissolve is set on 1-bit panels: renders draw binary pixels.
	Dissolve bool
}

// Render draws one wallpaper layer, or nil when it has nothing to draw.
type Render func(f Frame) *widgets.Sprite

var (
	typesMu sync.RWMutex
	types   = map[Type][]Render{}
)

// RegisterType adds a wallpaper type drawn by the given renders, bottom first.
// One render is a plain type; several make a virtual type that combines them.
func RegisterType(name Type, renders ...Render) {
	if name == "" || name == None || len(renders) == 0 {
		return
	}
	typesMu.Lock()
	defer typesMu.Unlock()
	types[name] = renders
}

// TypeNames returns none and every registered type, sorted after none.
func TypeNames() []string {
	typesMu.RLock()
	names := make([]string, 0, len(types))
	for t := range types {
		names = append(names, string(t))
	}
	typesMu.RUnlock()
	sort.Strings(names)
	return append([]string{string(None)}, names...)
}

func rendersFor(t Type) []Render {
	typesMu.RLock()
	defer typesMu.RUnlock()
	return types[t]
}

// Sprites returns the wallpaper's sprites for this frame at the reserved
// wallpaper depth, or nil when no wallpaper is drawn. now is the region's
// frame instant.
func Sprites(s Settings, p decorations.Panel, accent color.RGBA, now time.Time) []widgets.Sprite {
	if !s.Active() || p.Width < 1 || p.Height < 1 {
		return nil
	}
	f := Frame{
		Settings: s,
		Panel:    p,
		Color:    decorations.ResolveColor(s.Color, accent),
		Accent:   accent,
		Dissolve: p.Mono,
	}
	if p.Mono {
		f.Color = decorations.White
	}
	if p.Fast && s.Animate {
		f.At = now
	}
	var out []widgets.Sprite
	for _, r := range rendersFor(s.Type) {
		if sp := r(f); sp != nil && sp.Image != nil {
			layer := *sp
			layer.Z = widgets.ZWallpaper
			out = append(out, layer)
		}
	}
	return out
}

// Place returns sprites with the wallpaper's sprites first, so nothing can
// sort beneath them.
func Place(sprites, wallpaper []widgets.Sprite) []widgets.Sprite {
	if len(wallpaper) == 0 {
		return sprites
	}
	out := make([]widgets.Sprite, 0, len(wallpaper)+len(sprites))
	out = append(out, wallpaper...)
	return append(out, sprites...)
}
