package source

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	xdraw "golang.org/x/image/draw"
)

// Fit is how a picture fits the panel bounds.
type Fit string

const (
	// FitTruncate draws the picture at its own size from the top left,
	// cropping what does not fit.
	FitTruncate Fit = "truncate"
	// FitCenter draws the picture at its own size, centered.
	FitCenter Fit = "center"
	// FitScale scales the picture to fit inside the panel, keeping its
	// aspect ratio, centered.
	FitScale Fit = "scale"
	// FitFill scales the picture to cover the panel, keeping its aspect
	// ratio and cropping the overflow equally on both sides.
	FitFill Fit = "fill"
	// FitStretch scales the picture to the panel, ignoring its aspect ratio.
	FitStretch Fit = "stretch"
)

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

// Place draws src onto a new w×h canvas of the background color bg, fitted as
// fit says. Transparent parts of src show the background.
func Place(src image.Image, w, h int, fit Fit, bg color.RGBA) *image.RGBA {
	canvas := image.NewRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 || w <= 0 || h <= 0 {
		return canvas
	}
	var dst image.Rectangle
	switch fit {
	case FitStretch:
		dst = canvas.Bounds()
	case FitScale:
		s := ScaleToFit(sw, sh, w, h)
		dst = centered(s.Width, s.Height, w, h)
	case FitFill:
		r := math.Max(float64(w)/float64(sw), float64(h)/float64(sh))
		dst = centered(int(math.Ceil(float64(sw)*r)), int(math.Ceil(float64(sh)*r)), w, h)
	case FitCenter:
		dst = centered(sw, sh, w, h)
	default: // truncate
		dst = image.Rect(0, 0, sw, sh)
	}
	if dst.Dx() == sw && dst.Dy() == sh {
		draw.Draw(canvas, dst, src, sb.Min, draw.Over)
	} else {
		xdraw.BiLinear.Scale(canvas, dst, src, sb, xdraw.Over, nil)
	}
	return canvas
}

// centered is the w×h rectangle centered in an outerW×outerH one. It starts
// above or left of the origin when it is larger.
func centered(w, h, outerW, outerH int) image.Rectangle {
	x, y := (outerW-w)/2, (outerH-h)/2
	return image.Rect(x, y, x+w, y+h)
}
