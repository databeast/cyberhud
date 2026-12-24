// Package fan renders a cooling-fan icon: a ring around a hub with radial
// blades. The caller sets the blade angle, so spinning the fan is a matter of
// rendering it at a new angle each frame.
package fan

import (
	"image"
	"image/color"
	"math"

	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/ggrender"
)

// DefaultBlades is the blade count of a Config that sets none.
const DefaultBlades = 5

// minSide is the smallest bounds side that draws a fan.
const minSide = 5

// supersample is the factor the fan is drawn at before it is filtered down,
// which keeps the blade edges clean at the small sizes panels give it.
const supersample = 3

// Config holds all parameters for fan rendering.
type Config struct {
	Bounds     image.Rectangle // Pixel region for rendering; the fan is centered in it.
	Angle      float64         // Rotation of the blades in radians, clockwise on screen.
	Blades     int             // Blade count (zero → DefaultBlades).
	Foreground color.RGBA      // Ring, blades and hub (zero value → opaque white).
	Background color.RGBA      // Inside the ring (zero value → opaque black).
}

// Render draws the fan. It returns nil when Bounds is too small to show one.
func Render(cfg Config) *widgets.Sprite {
	w, h := cfg.Bounds.Dx(), cfg.Bounds.Dy()
	if w < minSide || h < minSide {
		return nil
	}
	blades := cfg.Blades
	if blades <= 0 {
		blades = DefaultBlades
	}
	fg := cfg.Foreground
	if fg == (color.RGBA{}) {
		fg = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
	bg := cfg.Background
	if bg == (color.RGBA{}) {
		bg = color.RGBA{A: 255}
	}

	canvas := ggrender.NewCanvas(w, h, ggrender.Supersample(supersample))
	cx, cy := float64(w)/2, float64(h)/2
	outer := math.Min(cx, cy)
	ring := math.Max(1, outer*0.14)

	canvas.FillCircle(cx, cy, outer, fg)
	canvas.FillCircle(cx, cy, outer-ring, bg)

	// Each blade is a wedge a little under half the spacing between blades
	// wide, so the gaps between blades stay open.
	spacing := 2 * math.Pi / float64(blades)
	half := spacing * 0.3
	bladeR := outer - ring*1.5
	for i := 0; i < blades; i++ {
		a := cfg.Angle + float64(i)*spacing
		canvas.FillArc(cx, cy, bladeR, a-half, a+half, fg)
	}

	// The hub covers the wedge points and gives the blades a center.
	canvas.FillCircle(cx, cy, math.Max(1.5, outer*0.22), fg)

	return canvas.ToResult(cfg.Bounds.Min, "fan")
}
