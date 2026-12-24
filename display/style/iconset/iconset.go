// Package iconset draws glyphs of the icon font as sprites.
package iconset

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/fontpin"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/widgets"
)

// Set draws glyphs of the icon font. The font is 24 pixels square and its
// glyphs ink only part of that cell, so every size and position here is of the
// glyph's ink, cropped out of its cell: a glyph then centres on what is
// visible.
//
// A glyph is scaled by a whole factor with nearest-neighbour, which keeps it
// crisp; a smooth magnification would smear it.
type Set struct {
	face font.Face
	ink  map[rune]image.Rectangle
}

// New is the icon font as pinned for the context. reason is the pin's reason
// in the style report, as for any style that draws the icon font.
func New(ctx style.StyleContext, reason string) *Set {
	return &Set{
		face: fontpin.Pin(ctx, font.MaterialIcons24ID, reason).Face,
		ink:  map[rune]image.Rectangle{},
	}
}

// OK reports whether the icon font is available.
func (s *Set) OK() bool {
	if s == nil || s.face == nil {
		return false
	}
	m := s.face.Metrics()
	return m.GlyphWidth > 0 && m.GlyphHeight > 0
}

// Bounds is the ink of glyph r within its cell: empty for a glyph with no ink.
func (s *Set) Bounds(r rune) image.Rectangle {
	if !s.OK() || r == 0 {
		return image.Rectangle{}
	}
	if b, ok := s.ink[r]; ok {
		return b
	}
	m := s.face.Metrics()
	b := image.Rectangle{Min: image.Pt(m.GlyphWidth, m.GlyphHeight)}
	for row := 0; row < m.GlyphHeight; row++ {
		bits := s.face.GlyphRow(r, row)
		for col := 0; col < m.GlyphWidth; col++ {
			if bits&(1<<uint(31-col)) == 0 {
				continue
			}
			b.Min.X, b.Min.Y = min(b.Min.X, col), min(b.Min.Y, row)
			b.Max.X, b.Max.Y = max(b.Max.X, col+1), max(b.Max.Y, row+1)
		}
	}
	if b.Max.X <= b.Min.X || b.Max.Y <= b.Min.Y {
		b = image.Rectangle{}
	}
	s.ink[r] = b
	return b
}

// Size is the width and height of glyph r's ink scaled by a whole factor.
func (s *Set) Size(r rune, scale int) image.Point {
	b := s.Bounds(r)
	return image.Pt(b.Dx()*scale, b.Dy()*scale)
}

// Sprite is glyph r's ink in color col, scaled by a whole factor, with no
// position yet (the caller places it). Nil for a glyph with no ink.
func (s *Set) Sprite(r rune, scale int, col color.RGBA, label string) *widgets.Sprite {
	b := s.Bounds(r)
	if b.Empty() || scale < 1 {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, b.Dx()*scale, b.Dy()*scale))
	for row := b.Min.Y; row < b.Max.Y; row++ {
		bits := s.face.GlyphRow(r, row)
		for c := b.Min.X; c < b.Max.X; c++ {
			if bits&(1<<uint(31-c)) == 0 {
				continue
			}
			x0, y0 := (c-b.Min.X)*scale, (row-b.Min.Y)*scale
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.SetRGBA(x0+dx, y0+dy, col)
				}
			}
		}
	}
	return &widgets.Sprite{Image: img, Label: label}
}
