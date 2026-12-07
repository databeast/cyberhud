package backdrop

import (
	"image"
	"image/color"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/gradient"
)

// GradientConfig configures a color gradient backdrop.
type GradientConfig struct {
	// Bounds is the panel area the gradient fills.
	Bounds image.Rectangle
	// Style is gradient.Linear or gradient.Radial.
	Style gradient.Style
	// Angle is a linear gradient's direction in degrees, clockwise from
	// 12 o'clock (0 = top to bottom, 90 = left to right).
	Angle float64
	// Stops are the colors along the gradient, at least two. Each stop's
	// alpha is the backdrop's intensity at that point, as a grid's color
	// alpha is its intensity.
	Stops []gradient.ColorStop
	// Dissolve draws for a 1-bit panel: each pixel is fully on or off, lit
	// through an ordered dither with a density that follows its brightness,
	// so a faint region reads as sparse dots instead of vanishing.
	Dissolve bool
	// Breathe is the cycle of a slow intensity pulse: the gradient dims by
	// BreatheDepth and returns to full. Zero means still.
	Breathe time.Duration
	// BreatheDepth is how far the pulse dims, as a fraction of full intensity.
	// Zero means 0.5.
	BreatheDepth float64
}

// defaultBreatheDepth dims a breathing gradient to half intensity at the
// bottom of its cycle: a backdrop is already faint, so a shallower dip would
// not read.
const defaultBreatheDepth = 0.5

// Gradient renders the gradient backdrop at the frame instant at. A still
// gradient ignores at; a breathing one dims and returns to full over each
// cycle, at full intensity at the zero time (the settled frame). It returns nil
// for an empty area or a gradient the gradient widget rejects (fewer than two
// stops).
func Gradient(cfg GradientConfig, at time.Time) *widgets.Sprite {
	w, h := cfg.Bounds.Dx(), cfg.Bounds.Dy()
	if w < 1 || h < 1 {
		return nil
	}
	fill := gradient.Render(gradient.Config{
		Style:  cfg.Style,
		Angle:  cfg.Angle,
		Bounds: image.Rect(0, 0, w, h),
		Stops:  cfg.Stops,
	})
	if fill == nil {
		return nil
	}
	src, ok := fill.Image.(*image.RGBA)
	if !ok {
		return nil
	}

	level := breatheLevel(cfg, at)

	// The gradient widget writes straight (unpremultiplied) colors; convert
	// each pixel to premultiplied, or to an on/off dot when dissolving.
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := src.PixOffset(x, y)
			c := color.RGBA{src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3]}
			c.A = uint8(math.Round(float64(c.A) * level))
			if cfg.Dissolve {
				f := texteffect.FadeFromOpacity(brightness(c))
				px, py := cfg.Bounds.Min.X+x, cfg.Bounds.Min.Y+y
				if texteffect.Coverage(px, py, f, texteffect.Dissolve) != 0 {
					plot(img, x, y, opaque(c), 1)
				}
				continue
			}
			plot(img, x, y, c, 1)
		}
	}
	return &widgets.Sprite{Image: img, Position: cfg.Bounds.Min, Label: "backdrop-gradient", Z: -1}
}

// breatheLevel is the intensity multiplier at the instant: 1 when still or at
// the zero time, otherwise a smooth dip to 1-depth and back over each cycle.
func breatheLevel(cfg GradientConfig, at time.Time) float64 {
	if cfg.Breathe <= 0 || at.IsZero() {
		return 1
	}
	depth := cfg.BreatheDepth
	if depth <= 0 {
		depth = defaultBreatheDepth
	}
	if depth > 1 {
		depth = 1
	}
	return 1 - depth*(1-math.Cos(2*math.Pi*phase(at, cfg.Breathe)))/2
}

// brightness is how lit a straight-alpha color appears, 0..1: its BT.601
// luminance scaled by its alpha. (hardware/driver.Luminance is the drivers'
// copy of the weights; a display widget does not import the hardware layer.)
func brightness(c color.RGBA) float64 {
	luma := (0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)) / 255
	return luma * float64(c.A) / 255
}
