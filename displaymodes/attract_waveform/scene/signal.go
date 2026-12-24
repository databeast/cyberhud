package scene

import (
	"math"

	"github.com/databeast/cyberhud/display/mathx"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

const colorDepth = panelcap.DepthColor

// partials is one trace's additive-synthesis stack.
type partials struct {
	freqs  []float64 // spatial frequency (cycles across the sweep) per partial
	phases []float64 // per-partial phase drift rate
	gains  []float64 // per-partial amplitude weight
}

// irrationalRatios are mutually incommensurate frequency ratios (√2, φ, √5,
// e/2, π/2 ...), so partial sums never line up into a short period.
var irrationalRatios = []float64{
	1.0,
	math.Sqrt2,
	1.6180339887,
	math.Sqrt(5),
	math.E / 2.0,
	math.Pi/2 + 0.37,
}

// buildPartials is trace's partial stack. baseFreq keeps one broad
// undulation across the sweep, never a row of identical humps; the higher
// partials ride on it at irrational multiples, each drifting at its own slow
// rate and carrying less energy (1/f-ish), tilted per trace.
func buildPartials(trace int, baseFreq float64) partials {
	ft := float64(trace)
	seed := 0.73*ft + 0.19
	n := len(irrationalRatios)
	sp := partials{freqs: make([]float64, n), phases: make([]float64, n), gains: make([]float64, n)}
	for i, ratio := range irrationalRatios {
		sp.freqs[i] = baseFreq * ratio
		sp.phases[i] = 0.11 + 0.043*float64(i) + 0.017*math.Sin(seed+ft)
		sp.gains[i] = (1.0 / (1.0 + 1.6*float64(i))) * (0.85 + 0.3*math.Sin(seed*1.7+float64(i)))
	}
	return sp
}

// sample is the trace's value in [-1,1] at sweep position u in [0,1] and
// time t.
func (sp partials) sample(u, t float64) float64 {
	var sum, norm float64
	for i := range sp.freqs {
		phase := t * sp.phases[i] * 2.0 * math.Pi
		sum += sp.gains[i] * math.Sin(u*sp.freqs[i]*2.0*math.Pi+phase)
		norm += sp.gains[i]
	}
	if norm == 0 {
		return 0
	}
	return sum / norm
}

// envelope is a slow-wandering amplitude multiplier with sparse bursts, so
// the signal surges and calms instead of droning: a breathing swell, a swell
// travelling along the sweep, and a narrow burst sweeping a wandering
// position that comes and goes.
func envelope(u, t, traceSeed float64) float64 {
	breath := 0.68 + 0.32*math.Sin(t*0.37+traceSeed*2.1)
	travel := 0.5 + 0.5*math.Sin((u*2.3-t*0.21+traceSeed)*2.0*math.Pi*0.18)
	env := breath * (0.6 + 0.4*travel)
	burstPos := math.Mod(t*0.13+traceSeed*0.61, 1.0)
	d := u - burstPos
	burst := 0.9 * math.Exp(-(d*d)/(2*0.015*0.015))
	gate := math.Max(0, math.Sin(t*0.29+traceSeed*3.3))
	env += burst * gate
	return mathx.Clamp(env, 0.25, 1.6)
}

// traceColor is trace's phosphor hue, from the classic scope palette (green,
// cyan, amber, magenta), breathing slowly near its anchor so it lives without
// turning muddy.
func traceColor(trace int, t float64) (float64, float64, float64) {
	anchors := []float64{0.33, 0.50, 0.12, 0.85}
	h := math.Mod(anchors[trace%len(anchors)]+0.015*math.Sin(t*0.21+float64(trace)), 1.0)
	if h < 0 {
		h++
	}
	return sharedcolor.HSV(h, 0.9, 1.0)
}

// vertical reports whether traces run vertically: as the direction says, or
// on "auto" when the panel is portrait.
func vertical(direction string, w, h int) bool {
	switch direction {
	case "vertical":
		return true
	case "horizontal":
		return false
	}
	return h > w
}
