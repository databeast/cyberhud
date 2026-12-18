package greeble

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/databeast/cyberhud/display/widgets"
)

// PipState is the state one pip shows.
type PipState int

const (
	// PipEmpty is a pending step: a hollow square.
	PipEmpty PipState = iota
	// PipActive is the step in progress: filled in ActiveColor when lit,
	// hollow in ActiveColor when not. The caller drives the blink.
	PipActive
	// PipFilled is a completed step: a solid square.
	PipFilled
	// PipFailed is a failed step: solid in FailedColor with a cross cut out,
	// so it still reads as failed on a 1-bit panel where the color is lost.
	PipFailed
)

// PipsConfig configures a row (or column) of step pips, a compact progress
// indicator for a fixed sequence of steps.
type PipsConfig struct {
	// Bounds is the area the pips are centered in.
	Bounds image.Rectangle
	// States is one entry per pip, in order.
	States []PipState
	// Vertical stacks the pips top to bottom instead of left to right.
	Vertical bool
	// Size is the pip edge in pixels. Zero means the largest that fits, capped
	// at MaxSize.
	Size int
	// MaxSize caps an automatic Size. Zero means no cap beyond the bounds.
	MaxSize int
	// Color draws empty and filled pips; ActiveColor the active pip;
	// FailedColor a failed pip. Zero ActiveColor/FailedColor mean Color. Alpha
	// is ignored: greebles draw opaque pixels.
	Color, ActiveColor, FailedColor color.RGBA
	// ActiveLit is the active pip's blink phase.
	ActiveLit bool
}

// Pips renders the pips. A pip smaller than 3 pixels has no room for a hollow
// interior, so at that size an empty pip is simply not drawn and the row reads
// as a filling bar.
func Pips(cfg PipsConfig) *widgets.Sprite {
	w, h := cfg.Bounds.Dx(), cfg.Bounds.Dy()
	n := len(cfg.States)
	if w < 1 || h < 1 || n == 0 {
		return nil
	}
	along, across := w, h
	if cfg.Vertical {
		along, across = h, w
	}
	size := cfg.Size
	if size <= 0 {
		size = fitPipSize(along, across, n, cfg.MaxSize)
	}
	if size < 1 {
		return nil
	}
	gap := pipGap(size)
	total := n*size + (n-1)*gap
	start := max(0, (along-total)/2)
	off := max(0, (across-size)/2)

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, st := range cfg.States {
		p := start + i*(size+gap)
		r := image.Rect(p, off, p+size, off+size)
		if cfg.Vertical {
			r = image.Rect(off, p, off+size, p+size)
		}
		drawPip(img, r, st, cfg)
	}
	return &widgets.Sprite{Image: img, Place: widgets.At(cfg.Bounds.Min), Label: "greeble-pips"}
}

// pipGap is the spacing between pips of a given size.
func pipGap(size int) int { return max(1, size/3) }

// fitPipSize is the largest pip edge for n pips in a strip of the given length
// and thickness.
func fitPipSize(along, across, n, maxSize int) int {
	size := across
	if maxSize > 0 {
		size = min(size, maxSize)
	}
	for ; size > 0; size-- {
		if n*size+(n-1)*pipGap(size) <= along {
			return size
		}
	}
	return 0
}

func drawPip(img *image.RGBA, r image.Rectangle, st PipState, cfg PipsConfig) {
	base := opaque(cfg.Color)
	active := base
	if cfg.ActiveColor != (color.RGBA{}) {
		active = opaque(cfg.ActiveColor)
	}
	failed := base
	if cfg.FailedColor != (color.RGBA{}) {
		failed = opaque(cfg.FailedColor)
	}
	switch st {
	case PipFilled:
		fill(img, r, base)
	case PipActive:
		if cfg.ActiveLit {
			fill(img, r, active)
		} else {
			outline(img, r, active)
		}
	case PipFailed:
		fill(img, r, failed)
		if r.Dx() >= 5 {
			cross(img, r.Inset(1), color.RGBA{})
		}
	default:
		outline(img, r, base)
	}
}

func fill(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	draw.Draw(img, r, image.NewUniform(c), image.Point{}, draw.Src)
}

// outline draws a 1-pixel hollow square; below 3 pixels there is no interior,
// so nothing is drawn.
func outline(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	if r.Dx() < 3 || r.Dy() < 3 {
		return
	}
	fill(img, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), c)
	fill(img, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), c)
	fill(img, image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), c)
	fill(img, image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), c)
}

// cross clears both diagonals of r (transparent), cutting an X into a filled pip.
func cross(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	n := min(r.Dx(), r.Dy())
	for i := 0; i < n; i++ {
		img.SetRGBA(r.Min.X+i, r.Min.Y+i, c)
		img.SetRGBA(r.Max.X-1-i, r.Min.Y+i, c)
	}
}

func opaque(c color.RGBA) color.RGBA {
	c.A = 0xFF
	return c
}
