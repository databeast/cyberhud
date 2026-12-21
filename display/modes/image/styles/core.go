// Package styles places the image mode's frame: the image, fitted to the
// panel inside any border frame, or a line saying there is none.
package styles

import (
	"image"

	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/image/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets"
)

// def is an image style: a named presentation (the mode's sub-styles) and
// its decoration defaults. Every one fits any panel.
type def struct {
	id    style.ID
	decor decorations.Defaults
}

var _ style.Style[source.View] = def{}

func (d def) ID() style.ID                             { return d.id }
func (d def) Requirements() style.SurfaceRequirements  { return d.id.Requirements() }
func (d def) DecorationDefaults() decorations.Defaults { return d.decor }
func (d def) Supports(h textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), h)
}

// Build places the image fitted to the panel, clear of the border frame.
func (d def) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if v.Image == nil {
		return style.PlainText(v.Empty)
	}
	h := ctx.Hints()
	inset := ctx.Decor().Border.Inset()
	src := v.Image.Bounds()
	srcW, srcH := src.Dx(), src.Dy()

	targetW, targetH := h.PixelWidth-inset*2, h.PixelHeight-inset*2
	if targetW <= 0 || targetH <= 0 {
		targetW, targetH = srcW, srcH
	}
	var w, ht int
	switch v.Fit {
	case source.FitScale:
		s := ScaleToFit(srcW, srcH, targetW, targetH)
		w, ht = s.Width, s.Height
	case source.FitStretch:
		w, ht = targetW, targetH
	default: // truncate: native size from the origin
		w, ht = srcW, srcH
	}
	bounds := image.Rect(inset, inset, inset+w, inset+ht)
	return style.ViewData{Sprites: []widgets.Sprite{{
		Image: widgets.RGBA(v.Image),
		Place: widgets.Scaled(bounds),
		Label: "image",
	}}}
}

// DefaultStyle draws the image alone.
var DefaultStyle = def{id: style.ID{Named: "default"}}

// BorderedStyle draws the image in a sharp border frame.
var BorderedStyle = def{id: style.ID{Named: "bordered"}, decor: border.On("sharp")}

// ScaledDimensions holds the result of aspect-ratio-preserving scaling.
type ScaledDimensions struct {
	Width  int
	Height int
}

// ScaleToFit computes the largest dimensions that fit within targetW×targetH
// while preserving the aspect ratio of srcW×srcH. Returns the source dimensions
// if either source or target dimension is zero or negative.
func ScaleToFit(srcW, srcH, targetW, targetH int) ScaledDimensions {
	if srcW <= 0 || srcH <= 0 || targetW <= 0 || targetH <= 0 {
		return ScaledDimensions{Width: max(srcW, 1), Height: max(srcH, 1)}
	}
	ratio := min(float64(targetW)/float64(srcW), float64(targetH)/float64(srcH))
	return ScaledDimensions{
		Width:  max(int(float64(srcW)*ratio), 1),
		Height: max(int(float64(srcH)*ratio), 1),
	}
}
