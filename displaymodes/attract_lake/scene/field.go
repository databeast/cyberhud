package scene

import (
	"math"

	"github.com/databeast/cyberhud/displaymodes/attract_lake/source"
)

// The ring's shape, in units of the panel's shorter side.
const (
	ringSpeed   = 0.14 // how fast a ring spreads, sides per second
	ringWidth   = 0.02 // a ring's envelope width at birth
	ringGrow    = 0.8  // how much wider the envelope is at the end of its life
	ringWaves   = 2.2  // wave number, in 1/envelope widths
	ringStart   = 0.03 // radius that sets how fast a ring weakens as it spreads
	impactTime  = 0.25 // seconds a drop's splash glints
	minRingW    = 1.1  // narrowest envelope, pixels
	minRingSpan = 3.0  // slowest spread, pixels per second
	minStart    = 1.5  // smallest start radius, pixels
	cutoff      = 3.0  // envelope widths a ring reaches either side of its crest
)

// field is the water: at each pixel, the slope of its surface (sx, sy), its
// height h, and the glint of a fresh splash.
type field struct {
	w, h       int
	sx, sy, hh []float32
	glint      []float32
}

func newField(w, h int) *field {
	n := w * h
	return &field{w: w, h: h, sx: make([]float32, n), sy: make([]float32, n), hh: make([]float32, n), glint: make([]float32, n)}
}

// ringWidthFor is the envelope width of a ring on a panel of the given shorter
// side, at the start of its life.
func ringWidthFor(short float64) float64 { return math.Max(minRingW, ringWidth*short) }

// ripple adds drop d's ring to the field. The ring is a wave packet, a cosine
// under a Gaussian envelope, spreading from the drop at a steady speed. It
// widens and weakens as it goes, and weakens faster as the circle it must cover
// grows.
func (f *field) ripple(d source.Drop, short float64) {
	cx, cy := d.X*float64(f.w), d.Y*float64(f.h)
	life := d.Age / source.Life
	r := math.Max(ringSpeed*short, minRingSpan) * d.Age
	wd := ringWidthFor(short) * (1 + ringGrow*life)
	k := ringWaves / wd
	r0 := math.Max(minStart, ringStart*short)
	amp := (1 - life) * (1 - life) * math.Sqrt(r0/(r+r0))

	reach := r + cutoff*wd
	x0, x1 := max(int(cx-reach), 0), min(int(cx+reach)+1, f.w)
	y0, y1 := max(int(cy-reach), 0), min(int(cy+reach)+1, f.h)
	for y := y0; y < y1; y++ {
		dy := float64(y) + 0.5 - cy
		for x := x0; x < x1; x++ {
			dx := float64(x) + 0.5 - cx
			dist := math.Hypot(dx, dy)
			u := dist - r
			if math.Abs(u) > cutoff*wd || dist < 0.5 {
				continue
			}
			e := amp * math.Exp(-u*u/(wd*wd))
			cs, sn := math.Cos(k*u), math.Sin(k*u)
			slope := e * (-2*u/(wd*wd)*cs - k*sn)
			i := y*f.w + x
			f.sx[i] += float32(slope * dx / dist)
			f.sy[i] += float32(slope * dy / dist)
			f.hh[i] += float32(e * cs)
		}
	}
	f.splash(cx, cy, d.Age, r0)
}

// splash adds the bright spot where a drop has just landed, fading over
// impactTime.
func (f *field) splash(cx, cy, age, r0 float64) {
	if age >= impactTime {
		return
	}
	g := 1 - age/impactTime
	reach := 2.5 * r0
	x0, x1 := max(int(cx-reach), 0), min(int(cx+reach)+1, f.w)
	y0, y1 := max(int(cy-reach), 0), min(int(cy+reach)+1, f.h)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			f.glint[y*f.w+x] += float32(g * math.Exp(-(dx*dx+dy*dy)/(r0*r0)))
		}
	}
}
