package scene

import (
	"math"

	kit "github.com/databeast/cyberhud/display/attractkit"
)

// neon is the signs' colours: magenta, violet, orange, hot pink, amber and
// ultraviolet blue.
var neon = [...][3]float64{
	{1.00, 0.16, 0.62},
	{0.61, 0.36, 1.00},
	{1.00, 0.48, 0.10},
	{1.00, 0.36, 0.54},
	{1.00, 0.69, 0.00},
	{0.29, 0.23, 1.00},
}

// topFade is how much of a sign's glow survives at the very top of the panel.
const topFade = 0.08

// Hash keys of each sign's fixed values.
const (
	keyKind = iota + 1
	keySize
	keyX
	keyY
	keyHue
	keyAmp
	keyDriftRate
	keyDriftPhase
	keyBobPhase
	keyPulseRate
)

// light is one sign's glow on the water: an ellipse of colour, soft at the rim
// and bright at the core.
type light struct {
	x, y, rx, ry, amp float64
	col               [3]float64
}

// lights are the signs reflected at c.T. Each has a fixed place, shape and
// colour hashed from its index, drifts sideways and bobs slightly, and its glow
// pulses. Some are round, some are tall streaks (a vertical sign smeared by the
// water) and some wide bars.
func lights(c *kit.Canvas, short float64) []light {
	w, h := float64(c.W), float64(c.H)
	n := max(5, min(18, c.W*c.H/5000))
	out := make([]light, 0, n)
	for i := range n {
		k := uint32(i)
		r := math.Max(1.5, (0.05+0.06*c.Rnd(k, keySize))*short)
		l := light{}
		switch c.Pick(3, k, keyKind) {
		case 0:
			l.rx, l.ry = r, 1.6*r
		case 1:
			l.rx, l.ry = 0.6*r, 3.2*r
		default:
			l.rx, l.ry = 2.4*r, 0.55*r
		}
		drift := math.Sin(c.T*(0.06+0.08*c.Rnd(k, keyDriftRate)) + 6.28*c.Rnd(k, keyDriftPhase))
		bob := math.Sin(c.T*0.4 + 6.28*c.Rnd(k, keyBobPhase))
		l.x = c.Rnd(k, keyX)*w + drift*0.05*w
		// The city lies below the lake's far edge: most signs sit low.
		l.y = (1-math.Pow(1-c.Rnd(k, keyY), 1.5))*h + bob*0.012*h
		pulse := 0.9 + 0.1*math.Sin(c.T*(1+2*c.Rnd(k, keyPulseRate))+6.28*c.Rnd(k, keyBobPhase))
		l.amp = (0.55 + 0.45*c.Rnd(k, keyAmp)) * pulse
		l.col = neon[c.Pick(len(neon), k, keyHue)]
		out = append(out, l)
	}
	return out
}

// reflection is the picture on the water, before any ripple bends it: a dark
// gradient with each sign's glow added on top, as linear RGB.
func reflection(c *kit.Canvas, short float64) []float32 {
	w, h := c.W, c.H
	ref := make([]float32, w*h*3)
	for y := range h {
		t := float32(y) / float32(max(h-1, 1))
		r, g, b := 0.050*(1-t)+0.008*t, 0.012*(1-t)+0.004*t, 0.110*(1-t)+0.035*t
		for x := range w {
			i := (y*w + x) * 3
			ref[i], ref[i+1], ref[i+2] = r, g, b
		}
	}
	// The reflection fades toward the top of the panel, as though the city it
	// mirrors stands beyond the bottom edge of the lake.
	depth := make([]float64, h)
	for y := range h {
		t := float64(y) / float64(max(h-1, 1))
		depth[y] = topFade + (1-topFade)*t*t
	}
	for _, l := range lights(c, short) {
		x0, x1 := max(int(l.x-l.rx), 0), min(int(l.x+l.rx)+1, w)
		y0, y1 := max(int(l.y-l.ry), 0), min(int(l.y+l.ry)+1, h)
		for y := y0; y < y1; y++ {
			ny := (float64(y) + 0.5 - l.y) / l.ry
			fade := depth[y]
			for x := x0; x < x1; x++ {
				nx := (float64(x) + 0.5 - l.x) / l.rx
				q := nx*nx + ny*ny
				if q >= 1 {
					continue
				}
				halo := (1 - q) * (1 - q)
				core := math.Max(0, 1-q*6)
				v := fade * l.amp * (0.8*halo + 0.8*core*core)
				i := (y*w + x) * 3
				ref[i] += float32(v * l.col[0])
				ref[i+1] += float32(v * l.col[1])
				ref[i+2] += float32(v * l.col[2])
			}
		}
	}
	return ref
}

// reflect paints the reflection into c.Back as the water bends it. Each pixel
// takes the reflection from where the surface slope sends the eye, a ring's
// crest catches a pale glint, and the troughs dim a little.
func reflect(c *kit.Canvas, f *field, short float64) {
	w, h := c.W, c.H
	ref := reflection(c, short)
	w0 := ringWidthFor(short)
	bend := math.Max(0.05*short, 2.5) * w0 / ringWaves
	norm := w0 / ringWaves
	shimmer := math.Max(0.5, 0.004*float64(w))
	for y := range h {
		sway := shimmer * math.Sin(float64(y)*0.45+c.T*1.1)
		for x := range w {
			i := y*w + x
			sx, sy := float64(f.sx[i]), float64(f.sy[i])
			px := min(max(int(float64(x)+sx*bend+sway), 0), w-1)
			py := min(max(int(float64(y)+sy*bend), 0), h-1)
			j := (py*w + px) * 3
			lit := math.Max(0, (0.6*sx+0.8*sy)*norm)
			// A crest also lifts the water a little, so a ring shows against
			// dark water with no sign behind it.
			glint := math.Min(1, lit*lit*1.4) + math.Min(1, float64(f.glint[i])) + 0.15*math.Max(0, float64(f.hh[i]))
			shade := 1 + 0.25*math.Max(-1, math.Min(1, float64(f.hh[i])))
			o := c.Back.PixOffset(x, y)
			c.Back.Pix[o] = tone(float64(ref[j])*shade + 0.9*glint)
			c.Back.Pix[o+1] = tone(float64(ref[j+1])*shade + 0.78*glint)
			c.Back.Pix[o+2] = tone(float64(ref[j+2])*shade + 0.92*glint)
			c.Back.Pix[o+3] = 255
		}
	}
}

// tone maps linear light to a byte, easing bright values toward white.
func tone(v float64) uint8 {
	return uint8(math.Round(255 * (1 - math.Exp(-1.5*math.Max(0, v)))))
}
