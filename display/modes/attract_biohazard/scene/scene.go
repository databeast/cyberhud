package scene

import (
	"fmt"
	"image"
	"math"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// Biohazard is a containment-lab monitor: a pulsing hazard mark, a heartbeat
// trace scrolling across a grid, and arc gauges creeping into the red until the
// alarm sounds and the trace goes flat.
var Scene = kit.Scene{
	ID: "biohazard",
	Palette: kit.Palette{
		BG: kit.RGB(0x070A04), Dim: kit.RGB(0x2C3A12), Mid: kit.RGB(0x9ADB3A), Hi: kit.RGB(0xF0FFD0),
		Accent: kit.RGB(0xFFB000), Warn: kit.RGB(0xFF4D3A),
		Glow: kit.RGBA(0x9AE03A, 0x90), GhostL: kit.RGB(0xFF4D3A), GhostR: kit.RGB(0xE8FF70),
	},
	Poster: 0.55,
	Draw:   drawBiohazard,
}

// flatAt is how far through the run the trace goes flat.
const flatAt = 0.88

func gauss(u, m, s float64) float64 { return math.Exp(-((u - m) * (u - m)) / (2 * s * s)) }

// ecg is the heartbeat waveform at phase u (0..1 per beat): P, Q, R, S and T.
func ecg(u float64) float64 {
	return 0.12*gauss(u, 0.15, 0.04) - 0.15*gauss(u, 0.27, 0.012) + gauss(u, 0.30, 0.012) -
		0.25*gauss(u, 0.33, 0.012) + 0.3*gauss(u, 0.55, 0.05)
}

func drawBiohazard(c *kit.Canvas) {
	pal := c.Pal
	words := bioFor(c)
	th := max(1, c.U)
	alarm := c.P >= 0.7 && c.P < flatAt
	flat := c.P >= flatAt
	hot := pal.Mid
	if alarm || flat {
		hot = pal.Warn
	}

	// The hazard mark: three rings about a centre, in a ring.
	r := max(3, min(c.W*11/100, c.H*15/100))
	sx, sy := c.W*14/100+r/2, c.H*17/100+r/4
	if c.Tiny() {
		sx, sy, r = c.W/2, c.H/4, max(2, min(c.W, c.H)/4)
	}
	mark := c.Mix(pal.Warn, pal.Accent, 0.5+0.5*math.Sin(c.T*4))
	if c.Mono {
		mark = pal.Warn
	}
	kit.Ring(c.Fore, sx, sy, max(0, r-th), r, mark)
	for k := 0; k < 3; k++ {
		a := -math.Pi/2 + float64(k)*2*math.Pi/3
		kit.Ring(c.Fore, sx+int(math.Cos(a)*float64(r)*0.42), sy+int(math.Sin(a)*float64(r)*0.42),
			max(0, r*6/10-th), r*6/10, mark)
	}
	kit.Disc(c.Back, sx, sy, max(1, r/6), pal.BG)
	kit.Ring(c.Fore, sx, sy, 0, max(1, r/6), mark)

	// Heartbeat over a grid.
	top, bot := c.H*38/100, c.H*70/100
	mid, amp := (top+bot)/2, float64(bot-top)*0.42
	if !c.Mono {
		step := max(6, c.U*8)
		gl := c.Mix(pal.BG, pal.Dim, 0.6)
		for x := 0; x < c.W; x += step {
			kit.Fill(c.Back, image.Rect(x, top, x+1, bot), gl)
		}
		for y := top; y <= bot; y += step {
			kit.Fill(c.Back, image.Rect(0, y, c.W, y+1), gl)
		}
	}
	flatTime := math.Inf(1)
	if flat && c.P > 0 {
		flatTime = flatAt * c.T / c.P
	}
	const period, visible = 0.83, 4.0
	prev := image.Pt(-1, 0)
	for x := 0; x < c.W; x++ {
		tx := c.T - (1-float64(x)/float64(c.W))*visible
		v := 0.0
		if tx < flatTime && tx > -1e9 {
			v = ecg(math.Mod(math.Mod(tx, period)+period, period) / period)
		}
		p := image.Pt(x, mid-int(v*amp))
		if prev.X >= 0 {
			kit.Line(c.Fore, prev.X, prev.Y, p.X, p.Y, th, c.Mix(pal.Dim, hot, float64(x)/float64(c.W)))
		}
		prev = p
	}
	kit.Disc(c.Fore, prev.X-th, prev.Y, max(1, c.U*2), pal.Hi)

	if c.Small() {
		return
	}
	t := c.Type(8)
	kit.Text(c.Fore, t, words.title, sx+r+c.W/30, sy-t.H(), hot)
	kit.Text(c.Fore, t, words.sub, sx+r+c.W/30, sy+th*2, pal.Mid)
	pulse := "---"
	if !flat {
		pulse = fmt.Sprintf("%03d", 68+int(c.P*30)+int(4*math.Sin(c.T*2)))
	}
	reading := words.pulse + " " + pulse + " " + words.unit
	kit.Text(c.Fore, t, reading, c.W-c.W/20-t.Width(len(reading)), top-t.H()-th*2, pal.Hi)

	// Gauges: a 270 degree arc each, track beneath, value over it.
	rg := max(4, min(c.W*10/100, c.H*11/100))
	gy := c.H*85/100 - rg/4
	type gauge struct {
		label string
		v     float64
	}
	for i, g := range []gauge{
		{words.gauges[0], 0.25 + 0.7*c.P + 0.03*math.Sin(c.T*3)},
		{words.gauges[1], 0.9 - 0.55*c.P + 0.02*math.Sin(c.T*2.3)},
		{words.gauges[2], 0.5 + 0.35*c.P + 0.04*math.Sin(c.T*1.7)},
	} {
		v := math.Max(0, math.Min(1, g.v))
		gx := c.W * (20 + 30*i) / 100
		a0, a1 := math.Pi*0.75, math.Pi*2.25
		kit.Arc(c.Back, gx, gy, max(0, rg-max(2, c.U*3)), rg, a0, a1, pal.Dim)
		col := pal.Mid
		if (i == 0 && v > 0.7) || (i == 1 && v < 0.45) {
			col = pal.Warn
		}
		kit.Arc(c.Fore, gx, gy, max(0, rg-max(2, c.U*3)), rg, a0, a0+(a1-a0)*v, col)
		kit.TextC(c.Fore, t, fmt.Sprintf("%d", int(v*100)), gx, gy-t.H()/2, col)
		kit.TextC(c.Fore, t, g.label, gx, gy+rg+th, pal.Mid)
	}

	switch {
	case alarm:
		if kit.Blink(c.T, 0.6) {
			kit.Box(c.Fore, image.Rect(th, th, c.W-th, c.H-th), th*2, pal.Warn)
			kit.TextC(c.Fore, t, words.alarm, c.W/2, c.H-t.H()-c.H/40, pal.Warn)
		}
	case flat:
		if kit.Blink(c.T, 0.9) {
			kit.TextC(c.Fore, t, words.flat, c.W/2, c.H-t.H()-c.H/40, pal.Warn)
		}
	}
}
