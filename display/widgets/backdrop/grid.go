package backdrop

import (
	"image"
	"image/color"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/widgets"
)

// GridConfig configures a drifting grid backdrop.
type GridConfig struct {
	// Bounds is the panel area the grid fills.
	Bounds image.Rectangle
	// Spacing is the distance between grid lines in pixels. Zero means 16.
	Spacing int
	// DriftX and DriftY are the drift speed in pixels per second along each axis.
	// Either may be zero or negative.
	DriftX, DriftY float64
	// Color is the line color; its alpha is the grid's intensity.
	Color color.RGBA
	// Dissolve draws for a 1-bit panel: lines become sparse full-on dots that
	// read as faint, instead of a low-alpha line the panel would drop.
	Dissolve bool
}

// dotEvery is the dot pitch of a dissolved (1-bit) grid line.
const dotEvery = 4

// Grid renders the grid at the frame instant at. Lines move by sub-pixel amounts
// on panels with gray levels (each line splits its intensity across the two
// pixels it straddles), so a slow drift glides instead of stepping.
func Grid(cfg GridConfig, at time.Time) *widgets.Sprite {
	w, h := cfg.Bounds.Dx(), cfg.Bounds.Dy()
	if w < 1 || h < 1 {
		return nil
	}
	sp := cfg.Spacing
	if sp <= 0 {
		sp = 16
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	ox := axisOffset(at, cfg.DriftX, sp)
	oy := axisOffset(at, cfg.DriftY, sp)

	// Vertical lines.
	for p := -ox; p < float64(w); p += float64(sp) {
		x0 := int(math.Floor(p))
		frac := p - float64(x0)
		for y := 0; y < h; y++ {
			if cfg.Dissolve {
				if y%dotEvery == 0 {
					plot(img, int(math.Round(p)), y, opaque(cfg.Color), 1)
				}
				continue
			}
			plot(img, x0, y, cfg.Color, 1-frac)
			plot(img, x0+1, y, cfg.Color, frac)
		}
	}
	// Horizontal lines.
	for p := -oy; p < float64(h); p += float64(sp) {
		y0 := int(math.Floor(p))
		frac := p - float64(y0)
		for x := 0; x < w; x++ {
			if cfg.Dissolve {
				if x%dotEvery == 0 {
					plot(img, x, int(math.Round(p)), opaque(cfg.Color), 1)
				}
				continue
			}
			plot(img, x, y0, cfg.Color, 1-frac)
			plot(img, x, y0+1, cfg.Color, frac)
		}
	}
	return &widgets.Sprite{Image: img, Place: widgets.At(cfg.Bounds.Min), Label: "backdrop-grid", Z: -1}
}

// axisOffset is how far the grid has drifted along one axis at the instant,
// wrapped to [0, spacing).
func axisOffset(at time.Time, speed float64, spacing int) float64 {
	if speed == 0 {
		return 0
	}
	period := time.Duration(float64(spacing) / math.Abs(speed) * float64(time.Second))
	off := phase(at, period) * float64(spacing)
	if speed < 0 {
		off = float64(spacing) - off
	}
	return math.Mod(off, float64(spacing))
}

func opaque(c color.RGBA) color.RGBA {
	c.A = 255
	return c
}
