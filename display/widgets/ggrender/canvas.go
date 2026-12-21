package ggrender

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/widgets"
	"github.com/fogleman/gg"
	"golang.org/x/image/draw"
)

// Canvas wraps a gg.Context with dimension metadata, providing the drawable
// area for a single widget render pass.
type Canvas struct {
	ctx    *gg.Context
	width  int
	height int
	scale  int
}

// CanvasOption configures a canvas.
type CanvasOption func(*canvasConfig)

type canvasConfig struct{ scale int }

// Supersample draws at n times the canvas size. Coordinates stay in canvas
// pixels; Downsample (and Image, ToResult) return the canvas at its own size.
// Values below 2 leave the canvas unscaled.
func Supersample(n int) CanvasOption {
	return func(cfg *canvasConfig) {
		if n >= 2 {
			cfg.scale = n
		}
	}
}

// NewCanvas creates a Canvas with the given pixel dimensions.
// Returns nil if width or height <= 0.
// The canvas starts with a fully transparent background.
func NewCanvas(width, height int, opts ...CanvasOption) *Canvas {
	if width <= 0 || height <= 0 {
		return nil
	}
	cfg := canvasConfig{scale: 1}
	for _, opt := range opts {
		opt(&cfg)
	}
	ctx := gg.NewContext(width*cfg.scale, height*cfg.scale)
	if cfg.scale > 1 {
		ctx.Scale(float64(cfg.scale), float64(cfg.scale))
	}
	// gg.NewContext already initializes with transparent (zero) pixels
	return &Canvas{
		ctx:    ctx,
		width:  width,
		height: height,
		scale:  cfg.scale,
	}
}

// Image returns the canvas content at its own size.
func (c *Canvas) Image() image.Image {
	return c.Downsample()
}

// Clear fills the whole canvas with col, replacing what is there.
func (c *Canvas) Clear(col color.Color) {
	c.ctx.SetColor(col)
	c.ctx.Clear()
}

// FillPolygon fills the closed polygon pts.
func (c *Canvas) FillPolygon(pts []Point, col color.Color) {
	if len(pts) == 0 {
		return
	}
	c.ctx.MoveTo(pts[0].X, pts[0].Y)
	for _, p := range pts[1:] {
		c.ctx.LineTo(p.X, p.Y)
	}
	c.ctx.ClosePath()
	c.ctx.SetColor(col)
	c.ctx.Fill()
}

// StrokeSegments strokes every segment as one path, in one pass, so
// translucent strokes do not darken where segments overlap.
func (c *Canvas) StrokeSegments(segs []Segment, width float64, col color.Color) {
	if len(segs) == 0 {
		return
	}
	for _, s := range segs {
		c.ctx.MoveTo(s.A.X, s.A.Y)
		c.ctx.LineTo(s.B.X, s.B.Y)
	}
	c.ctx.SetLineWidth(width)
	c.ctx.SetColor(col)
	c.ctx.Stroke()
}

// Downsample returns the canvas at width x height, filtered with Catmull-Rom
// when supersampled. Without supersampling it returns the canvas's own image.
func (c *Canvas) Downsample() *image.RGBA {
	src := c.ctx.Image()
	if c.scale <= 1 {
		if rgba, ok := src.(*image.RGBA); ok {
			return rgba
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, c.width, c.height))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	return dst
}

// RGBA is the 8-bit colour gg's SetRGBA sets for these channels (each
// truncated as uint8(v*255)), for callers moving from gg's float colour API.
func RGBA(r, g, b, a float64) color.NRGBA {
	return color.NRGBA{R: uint8(r * 255), G: uint8(g * 255), B: uint8(b * 255), A: uint8(a * 255)}
}

// Point is a position in canvas pixels.
type Point struct{ X, Y float64 }

// Segment is a line between two points.
type Segment struct{ A, B Point }

// ToResult converts the Canvas content into a widgets.Sprite for compositing.
// Labels exceeding 128 runes are truncated.
func (c *Canvas) ToResult(position image.Point, label string) *widgets.Sprite {
	runes := []rune(label)
	if len(runes) > maxLabelLen {
		label = string(runes[:maxLabelLen])
	}
	return &widgets.Sprite{
		Image: widgets.RGBA(c.Downsample()),
		Place: widgets.At(position),
		Label: label,
	}
}
