package widgets

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
)

// Sprite is a positioned bitmap element used for rendering.
// Modes include Sprites in their view state for compositing onto surfaces.
//
// Build one with NewSprite. Its Image is premultiplied RGBA (every channel at
// most the alpha), which the type cannot enforce; a test checks every
// widget's output for it.
type Sprite struct {
	Image *image.RGBA // Pixel data; nil means skip.

	// Place is where the sprite is drawn: at a point, 1:1, or scaled into a
	// rectangle. The zero value draws the image 1:1 at the origin.
	Place Placement

	Label string // Accessibility/debug identifier (max 128 chars).

	// Z is the sprite's compositing depth relative to the text/cell plane.
	//
	// The text plane is the fixed datum: it is the first thing drawn at depth 0.
	// Sprites are drawn in ascending Z order around it, declaration order breaking
	// ties within a depth. The default (0) therefore draws a sprite *after* the
	// text — on top of it — which is the overwhelmingly common case (icons, bars,
	// labels decorating a row). Set a negative Z to sink a sprite *beneath* the
	// text: a full-panel gradient or backdrop is ZBehindText so the text reads on
	// top of it. 99% of styles never set this, because their elements do not
	// overlap.
	//
	// The extremes of the range are reserved for the framework's decorations
	// (wallpaper, border frame), which must sit beneath or above everything a
	// style draws. NewSprite refuses them; see Framework.
	Z ZDepth
}

// RGBA is img as premultiplied RGBA, for a sprite: img itself when it is
// already, otherwise a copy (draw converts any image's colours to
// premultiplied RGBA). Nil is nil.
func RGBA(img image.Image) *image.RGBA {
	if img == nil {
		return nil
	}
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}
	b := img.Bounds()
	out := image.NewRGBA(b)
	draw.Draw(out, b, img, b.Min, draw.Src)
	return out
}

// Placement is where a sprite is drawn: Rect's corner, 1:1, or scaled to
// fill Rect.
type Placement struct {
	Rect   image.Rectangle
	Scaled bool
}

// At is a placement 1:1 with the image's top-left at p.
func At(p image.Point) Placement { return Placement{Rect: image.Rectangle{Min: p, Max: p}} }

// Scaled is a placement scaling the image to fill r.
func Scaled(r image.Rectangle) Placement { return Placement{Rect: r, Scaled: true} }

// Placement is where the sprite is drawn, its Place.
func (s Sprite) Placement() Placement { return s.Place }

// Moved is the sprite drawn d further right and down.
func (s Sprite) Moved(d image.Point) Sprite {
	s.Place.Rect = s.Place.Rect.Add(d)
	return s
}

// ZDepth is a sprite's compositing depth around the text plane (0).
type ZDepth int32

const (
	// ZBehindText sinks a sprite beneath the text: a backdrop.
	ZBehindText ZDepth = -1
	// ZText draws a sprite just over the text, the default.
	ZText ZDepth = 0
)

// The framework decorations' depths, at the extremes of the range.
const (
	zWallpaper  ZDepth = -1 << 31       // the very bottom: the wallpaper
	zBackground ZDepth = zWallpaper + 1 // a background border, above the wallpaper
	zForeground ZDepth = 1<<31 - 1      // above every style sprite and the text plane
)

// Reserved reports whether z is one of the framework decorations' depths.
func (z ZDepth) Reserved() bool {
	return z == zWallpaper || z == zBackground || z == zForeground
}

// SpriteOption sets one of a sprite's optional fields.
type SpriteOption func(*Sprite)

// Labelled names the sprite, for diagnostics.
func Labelled(label string) SpriteOption { return func(s *Sprite) { s.Label = label } }

// WithZ sets the sprite's depth.
func WithZ(z ZDepth) SpriteOption { return func(s *Sprite) { s.Z = z } }

// ErrReservedDepth is NewSprite's error for a depth only the framework's
// decorations may use.
var ErrReservedDepth = errors.New("widgets: sprite depth is reserved for the framework's decorations")

// NewSprite is a sprite of img at place. It fails on a nil image and on a
// reserved depth; a depth is never clamped into range.
func NewSprite(img *image.RGBA, place Placement, opts ...SpriteOption) (Sprite, error) {
	if img == nil {
		return Sprite{}, errors.New("widgets: sprite with no image")
	}
	s := Sprite{Image: img, Place: place}
	for _, o := range opts {
		o(&s)
	}
	if s.Z.Reserved() {
		return Sprite{}, fmt.Errorf("%w: %d", ErrReservedDepth, s.Z)
	}
	return s, nil
}

// Layer is one of the framework decorations' layers.
type Layer int

const (
	// LayerNone is any depth a style may use.
	LayerNone Layer = iota
	// LayerWallpaper is the very bottom.
	LayerWallpaper
	// LayerBorderBack is a border beneath the style's sprites and text.
	LayerBorderBack
	// LayerBorderFront is a border above everything.
	LayerBorderFront
)

// Framework is s moved to a framework decoration's layer. It is for the
// wallpaper and border decorations only (display/wallpaper, display/border);
// a gate keeps it out of the display modes.
func Framework(s Sprite, l Layer) Sprite {
	switch l {
	case LayerWallpaper:
		s.Z = zWallpaper
	case LayerBorderBack:
		s.Z = zBackground
	case LayerBorderFront:
		s.Z = zForeground
	}
	return s
}

// Layer is the framework decoration layer s is on, or LayerNone.
func (s Sprite) Layer() Layer {
	switch s.Z {
	case zWallpaper:
		return LayerWallpaper
	case zBackground:
		return LayerBorderBack
	case zForeground:
		return LayerBorderFront
	}
	return LayerNone
}
