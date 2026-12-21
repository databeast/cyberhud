package backdrop

import (
	"image"
	"image/color"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/widgets"
)

// HorizonConfig configures the retro-futurist horizon: a perspective grid floor
// running to a vanishing point, a glow along the horizon, and a striped sun
// sitting on it.
type HorizonConfig struct {
	// Bounds is the panel area the horizon fills.
	Bounds image.Rectangle
	// Horizon is where the sky meets the floor, as a fraction of the height
	// from the top. Zero means 0.6.
	Horizon float64
	// Grid is the floor line color; its alpha is the floor's intensity. The
	// horizon line and the glow above it are drawn in it too.
	Grid color.RGBA
	// SunTop and SunBottom are the sun's colors at its crown and at the
	// horizon; their alphas are its intensity. A zero SunTop alpha draws no sun.
	SunTop, SunBottom color.RGBA
	// SunSize is the sun's radius as a fraction of the shorter side. Zero
	// means 0.3.
	SunSize float64
	// Lines is how many floor lines run to the vanishing point across the
	// width of the bottom edge. Zero means 8.
	Lines int
	// Speed is how many floor rows pass beneath the viewer per second, so the
	// floor rolls toward them. Zero is a still floor.
	Speed float64
	// Dissolve draws for a 1-bit panel: every pixel fully on or off. Lines are
	// solid where they are far enough apart to read and dropped where they
	// would merge, there is no horizon glow, and the sun is an ordered dither.
	Dissolve bool
}

// Tuning of the horizon geometry.
const (
	defaultHorizon = 0.6
	defaultSunSize = 0.3
	defaultLines   = 8
	// minLineGap is the spacing, in pixels, below which floor lines fade out
	// (or, dissolved, are dropped) so the floor never merges into a solid band
	// near the horizon.
	minLineGap = 6.0
	// horizonGlow is the height of the glow above the horizon as a fraction
	// of the sky.
	horizonGlow = 0.18
	// sunStripes is how many gaps cut across the lower half of the sun; they
	// thicken toward the horizon and drift down over sunStripePeriod.
	sunStripes      = 6
	sunStripePeriod = 5 * time.Second
	// floorDepth is how many floor rows are drawn before they reach the horizon.
	floorDepth = 48
)

// Horizon renders the horizon at the frame instant at. The floor rows roll
// toward the viewer and the sun's stripes drift down; the zero time is the
// settled frame. Floor lines move by sub-pixel amounts on panels with gray
// levels, so a slow roll glides instead of stepping.
func Horizon(cfg HorizonConfig, at time.Time) *widgets.Sprite {
	w, h := cfg.Bounds.Dx(), cfg.Bounds.Dy()
	if w < 1 || h < 1 {
		return nil
	}
	frac := cfg.Horizon
	if frac <= 0 || frac >= 1 {
		frac = defaultHorizon
	}
	hy := int(math.Round(float64(h) * frac))
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	if cfg.SunTop.A > 0 {
		drawSun(img, cfg, hy, at)
	}
	if !cfg.Dissolve {
		drawHorizonGlow(img, cfg.Grid, hy)
	}
	drawFloor(img, cfg, hy, at)
	// The horizon line itself, brighter than the floor.
	line := cfg.Grid
	line.A = uint8(min(255, int(line.A)*3/2))
	if cfg.Dissolve {
		line = opaque(line)
	}
	for x := 0; x < w; x++ {
		plot(img, x, hy, line, 1)
	}
	return &widgets.Sprite{Image: img, Place: widgets.At(cfg.Bounds.Min), Label: "backdrop-horizon", Z: -1}
}

// drawSun draws the sun: a disc resting on the horizon, shaded from SunTop at
// its crown to SunBottom at the horizon, its lower half cut by stripes that
// thicken toward the horizon.
func drawSun(img *image.RGBA, cfg HorizonConfig, hy int, at time.Time) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	size := cfg.SunSize
	if size <= 0 {
		size = defaultSunSize
	}
	r := size * float64(min(w, h))
	if r < 2 {
		return
	}
	cx := float64(w) / 2
	cy := float64(hy) - r*0.2 // mostly above the horizon, its base cut off
	drift := phase(at, sunStripePeriod)
	top := cy - r
	for y := max(0, int(top)); y < hy; y++ {
		fy := float64(y) + 0.5
		dy := fy - cy
		if math.Abs(dy) >= r {
			continue
		}
		t := (fy - top) / (2 * r) // 0 at the crown, 1 at the disc's bottom
		if stripeGap(t, drift) {
			continue
		}
		c := lerpRGBA(cfg.SunTop, cfg.SunBottom, t)
		half := math.Sqrt(r*r - dy*dy)
		x0, x1 := cx-half, cx+half
		for x := max(0, int(x0)); x <= min(w-1, int(x1)); x++ {
			// Anti-alias the rim: coverage is how much of the pixel the disc spans.
			cov := math.Min(float64(x)+1, x1) - math.Max(float64(x), x0)
			if cov <= 0 {
				continue
			}
			if cfg.Dissolve {
				f := texteffect.FadeFromOpacity(brightness(c) * cov)
				px, py := cfg.Bounds.Min.X+x, cfg.Bounds.Min.Y+y
				if texteffect.Coverage(px, py, f, texteffect.Dissolve) != 0 {
					plot(img, x, y, opaque(c), 1)
				}
				continue
			}
			plot(img, x, y, c, cov)
		}
	}
}

// stripeGap reports whether the sun row at t (0 crown, 1 base) falls in one of
// the gaps cut across its lower half. Gaps start thin at the middle and widen
// toward the base, and the pattern drifts down with drift (0..1).
func stripeGap(t, drift float64) bool {
	const start = 0.5
	if t < start {
		return false
	}
	u := (t - start) / (1 - start) // 0 at the middle, 1 at the base
	band := u*sunStripes - drift
	pos := band - math.Floor(band)
	return pos < 0.15+0.5*u
}

// drawHorizonGlow lights the sky just above the horizon in the grid color,
// strongest at the horizon and fading upward.
func drawHorizonGlow(img *image.RGBA, c color.RGBA, hy int) {
	gh := int(float64(hy) * horizonGlow)
	if gh < 1 {
		return
	}
	w := img.Rect.Dx()
	for y := hy - gh; y < hy; y++ {
		if y < 0 {
			continue
		}
		k := float64(y-(hy-gh)) / float64(gh)
		g := c
		g.A = uint8(float64(c.A) * 0.6 * k * k)
		for x := 0; x < w; x++ {
			plot(img, x, y, g, 1)
		}
	}
}

// drawFloor draws the perspective floor: rows that crowd toward the horizon and
// roll toward the viewer, and lines fanning out from the vanishing point.
func drawFloor(img *image.RGBA, cfg HorizonConfig, hy int, at time.Time) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	floor := float64(h - hy)
	if floor < 2 {
		return
	}
	// Rows: a row at depth z sits floor/z below the horizon; the nearest row
	// is at depth 1 (the bottom edge). Rolling decreases every depth, so rows
	// move down and spread apart as they approach.
	roll := 0.0
	if cfg.Speed != 0 {
		roll = phase(at, time.Duration(float64(time.Second)/math.Abs(cfg.Speed)))
	}
	for k := 0; k < floorDepth; k++ {
		z := float64(k) + 1 - roll
		if z < 1 {
			continue
		}
		gap := floor/z - floor/(z+1)
		weight := math.Min(1, gap/minLineGap)
		p := float64(hy) + floor/z
		if cfg.Dissolve {
			if gap < minLineGap/2 {
				break
			}
			y := int(math.Round(p))
			for x := 0; x < w; x++ {
				plot(img, x, y, opaque(cfg.Grid), 1)
			}
			continue
		}
		if weight < 0.05 {
			break
		}
		y0 := int(math.Floor(p))
		f := p - float64(y0)
		for x := 0; x < w; x++ {
			plot(img, x, y0, cfg.Grid, weight*(1-f))
			plot(img, x, y0+1, cfg.Grid, weight*f)
		}
	}

	// Fanning lines: line j meets the bottom edge j spacings from the center.
	lines := cfg.Lines
	if lines <= 0 {
		lines = defaultLines
	}
	spacing := float64(w) / float64(lines)
	cx := float64(w) / 2
	reach := lines * 3 // lines far off to the sides still cross the upper floor
	for y := hy + 1; y < h; y++ {
		t := (float64(y) + 0.5 - float64(hy)) / floor
		weight := math.Min(1, spacing*t/minLineGap)
		if cfg.Dissolve && weight < 0.5 {
			continue
		}
		for j := -reach; j <= reach; j++ {
			x := cx + float64(j)*spacing*t
			if x < -1 || x > float64(w) {
				continue
			}
			if cfg.Dissolve {
				plot(img, int(math.Round(x)), y, opaque(cfg.Grid), 1)
				continue
			}
			x0 := int(math.Floor(x))
			f := x - float64(x0)
			plot(img, x0, y, cfg.Grid, weight*(1-f))
			plot(img, x0+1, y, cfg.Grid, weight*f)
		}
	}
}

// lerpRGBA mixes a toward b by t (0..1), every channel including alpha.
func lerpRGBA(a, b color.RGBA, t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	mixc := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.RGBA{mixc(a.R, b.R), mixc(a.G, b.G), mixc(a.B, b.B), mixc(a.A, b.A)}
}
