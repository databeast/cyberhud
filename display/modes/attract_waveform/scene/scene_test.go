package scene

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/attract_waveform/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// traces draws the scene on a w x h canvas and returns its glowing layer,
// where the traces are drawn. live animates (the canvas has a frame
// instant); otherwise it is a slow panel's still.
func traces(p source.Policy, w, h int, live bool) *image.RGBA {
	sc := With(p)
	c := kit.NewCanvas(w, h, sc, false)
	c.Depth = panelcap.DepthColor
	c.T = Still
	if live {
		c.T = 2.0
		c.At = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	sc.Draw(c)
	return c.Fore
}

func lit(img *image.RGBA, x, y int) bool {
	p := img.RGBAAt(x, y)
	return p.A > 0 && (p.R > 0 || p.G > 0 || p.B > 0)
}

func TestStillFillsThePanel(t *testing.T) {
	p := source.DefaultPolicy()
	p.Traces, p.Amplitude, p.Density = 3, 0.8, 0.6
	img := traces(p, 400, 300, false)
	b := img.Bounds()
	bright := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if c := img.RGBAAt(x, y); c.A > 0 && (c.R > 200 || c.G > 200 || c.B > 200) {
				bright++
			}
		}
	}
	if total := b.Dx() * b.Dy(); bright <= total/20 {
		t.Fatalf("still waveform was too sparse: %d bright pixels out of %d", bright, total)
	}
}

func TestLiveTracesTouchBothEdges(t *testing.T) {
	p := source.DefaultPolicy()
	p.Traces, p.Amplitude, p.Density = 3, 0.75, 0.6
	img := traces(p, 240, 135, true)
	b := img.Bounds()
	left, right := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		if lit(img, b.Min.X, y) {
			left++
		}
		if lit(img, b.Max.X-1, y) {
			right++
		}
	}
	if left == 0 || right == 0 {
		t.Fatalf("waveform did not reach both edges: left=%d right=%d", left, right)
	}
}

// The envelope surges and lulls by design, so the range is what the traces
// cover over a few seconds, not at one instant.
func TestLiveTracesUseALargeVerticalRange(t *testing.T) {
	p := source.DefaultPolicy()
	p.Traces, p.Amplitude, p.Density = 3, 1.0, 0.6
	sc := With(p)
	const w, h = 240, 135
	minY, maxY := h, 0
	for at := 0.0; at < 8.0; at += 0.5 {
		c := kit.NewCanvas(w, h, sc, false)
		c.Depth = panelcap.DepthColor
		c.T = at
		c.At = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
		sc.Draw(c)
		img := c.Fore
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if lit(img, x, y) {
					minY, maxY = min(minY, y-b.Min.Y), max(maxY, y-b.Min.Y)
				}
			}
		}
	}
	if maxY-minY < (h*2)/3 {
		t.Fatalf("vertical excursion too small: minY=%d maxY=%d height=%d", minY, maxY, h)
	}
}

// Each trace gets a visibly different phosphor hue.
func TestTraceColorsAreDistinctPerTrace(t *testing.T) {
	r0, g0, b0 := traceColor(0, 1.0)
	r1, g1, b1 := traceColor(1, 1.0)
	r2, g2, b2 := traceColor(2, 1.0)
	if r0 == r1 && g0 == g1 && b0 == b1 {
		t.Fatalf("traces 0 and 1 share a colour: (%v,%v,%v)", r0, g0, b0)
	}
	if r1 == r2 && g1 == g2 && b1 == b2 {
		t.Fatalf("traces 1 and 2 share a colour: (%v,%v,%v)", r1, g1, b1)
	}
}

// Within one frame the trace is not a short periodic tile: its first and
// third quarters differ.
func TestSignalDoesNotRepeatAcrossSweep(t *testing.T) {
	sp := buildPartials(0, 0.8+0.6*0.5)
	var diff float64
	const n = 200
	for i := 0; i < n; i++ {
		u1 := 0.25 * float64(i) / float64(n)
		diff += math.Abs(sp.sample(u1, 2.0) - sp.sample(u1+0.5, 2.0))
	}
	if avg := diff / n; avg < 0.05 {
		t.Fatalf("signal looks periodic across the sweep (avg diff %.4f)", avg)
	}
}

// Successive moments of the signal differ.
func TestSignalEvolvesOverTime(t *testing.T) {
	sp := buildPartials(0, 0.8+0.6*0.5)
	var diff float64
	const n = 200
	for i := 0; i < n; i++ {
		u := float64(i) / float64(n)
		diff += math.Abs(sp.sample(u, 1.0) - sp.sample(u, 2.5))
	}
	if avg := diff / n; avg < 0.02 {
		t.Fatalf("signal barely changes over time (avg diff %.4f)", avg)
	}
}
