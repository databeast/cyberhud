package backdrop

import (
	"image"
	"image/color"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/widgets"
)

// ShimmerConfig configures a noise shimmer backdrop: sparse motes scattered over
// the area, each twinkling on its own slow cycle.
type ShimmerConfig struct {
	// Bounds is the panel area the shimmer fills.
	Bounds image.Rectangle
	// Cell is the size of the square cell that holds at most one mote. Zero means 6.
	Cell int
	// Density is the fraction of cells holding a mote, 0..1. Zero means 0.35.
	Density float64
	// Period is the mean twinkle cycle; each mote runs 0.6x to 1.4x of it. Zero
	// means 2.4s.
	Period time.Duration
	// Color is the mote color at full brightness; its alpha is the intensity.
	Color color.RGBA
	// Dissolve draws for a 1-bit panel: a mote is fully on near the peak of its
	// cycle and off otherwise.
	Dissolve bool
	// Seed picks the scatter pattern.
	Seed uint32
}

// moteSharpness shapes each twinkle: a mote spends most of its cycle dark and
// brightens briefly.
const moteSharpness = 4

// dissolveOn is the brightness above which a 1-bit mote is lit.
const dissolveOn = 0.55

// Shimmer renders the shimmer at the frame instant at. Work is one hash per
// cell rather than per pixel, so it is cheap on large panels.
func Shimmer(cfg ShimmerConfig, at time.Time) *widgets.Sprite {
	w, h := cfg.Bounds.Dx(), cfg.Bounds.Dy()
	if w < 1 || h < 1 {
		return nil
	}
	cell := cfg.Cell
	if cell <= 0 {
		cell = 6
	}
	density := cfg.Density
	if density <= 0 {
		density = 0.35
	}
	period := cfg.Period
	if period <= 0 {
		period = 2400 * time.Millisecond
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	for cy := 0; cy*cell < h; cy++ {
		for cx := 0; cx*cell < w; cx++ {
			hv := hash(cfg.Seed, uint32(cx), uint32(cy))
			if float64(hv%1000)/1000 >= density {
				continue
			}
			x := cx*cell + int((hv>>10)%uint32(cell))
			y := cy*cell + int((hv>>16)%uint32(cell))
			// Per-mote period and phase, so motes never pulse in unison.
			scale := 0.6 + 0.8*float64((hv>>20)&0xFF)/255
			offset := float64(hv>>28) / 16
			p := phase(at, time.Duration(float64(period)*scale)) + offset
			b := math.Pow(math.Max(0, math.Sin(2*math.Pi*p)), moteSharpness)
			if cfg.Dissolve {
				if b > dissolveOn {
					plot(img, x, y, opaque(cfg.Color), 1)
				}
				continue
			}
			plot(img, x, y, cfg.Color, b)
		}
	}
	return &widgets.Sprite{Image: img, Place: widgets.At(cfg.Bounds.Min), Label: "backdrop-shimmer", Z: -1}
}
