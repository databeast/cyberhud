package scene

import (
	"fmt"
	"image"
	"math"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// FlyThrough is a flight down a wireframe tunnel of rings, punching through a
// firewall gate every few rings, ending in a burst of light at the core.
var Scene = kit.Scene{
	ID: "flythrough",
	Palette: kit.Palette{
		BG: kit.RGB(0x0C0504), Dim: kit.RGB(0x5A2410), Mid: kit.RGB(0xFF7A2E), Hi: kit.RGB(0xFFE8D0),
		Accent: kit.RGB(0xFFD24A), Warn: kit.RGB(0xFF2E3E),
		Glow: kit.RGBA(0xFF6A20, 0xA0), GhostL: kit.RGB(0xFF2E3E), GhostR: kit.RGB(0xFFD24A),
	},
	Poster: 0.5,
	Draw:   drawFlyThrough,
}

const (
	tunnelRings = 14
	gateEvery   = 5
	coreAt      = 0.82
)

func drawFlyThrough(c *kit.Canvas) {
	pal := c.Pal
	words := flyFor(c)
	cx, cy := c.W/2, c.H/2
	speed := 1.7
	pos := c.T * speed
	if c.P > coreAt && c.P > 0 {
		pos = coreAt * c.T / c.P * speed // the flight ends at the core
	}
	base := int(math.Floor(pos))
	frac := pos - float64(base)
	r0 := float64(min(c.W, c.H)) * 0.16
	swayX, swayY := math.Sin(c.T*0.6)*float64(c.W)*0.1, math.Cos(c.T*0.45)*float64(c.H)*0.08

	// Speed lines streaming out of the vanishing point.
	if !c.Tiny() {
		gl := c.Mix(pal.BG, pal.Dim, 0.45)
		for i := 0; i < 28; i++ {
			a := float64(i) * 2 * math.Pi / 28
			kit.Line(c.Back, cx, cy, cx+int(math.Cos(a)*float64(c.W+c.H)), cy+int(math.Sin(a)*float64(c.W+c.H)), 1, gl)
		}
	}

	type corners [4]image.Point
	var prev corners
	havePrev := false
	flash := 0.0
	for k := tunnelRings; k >= 0; k-- {
		z := float64(k) - frac + 0.6
		if z < 0.25 {
			continue
		}
		s := 1 / z
		half := r0 * s
		if half > float64(c.W+c.H)*2 {
			continue
		}
		ox, oy := cx-int(swayX*s*0.35), cy-int(swayY*s*0.35)
		var cur corners
		for i, d := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			cur[i] = image.Pt(ox+int(d[0]*half), oy+int(d[1]*half))
		}
		gate := (base+k)%gateEvery == 0
		near := math.Min(1, s/2.2)
		col := c.Mix(pal.Dim, pal.Hi, near)
		th := max(1, int(float64(c.U)*s*0.9))
		if gate {
			col = c.Mix(pal.Warn, pal.Hi, near*0.4)
		}
		if havePrev {
			for i := range cur {
				kit.Line(c.Back, prev[i].X, prev[i].Y, cur[i].X, cur[i].Y, 1, c.Mix(pal.Dim, pal.Mid, near))
			}
		}
		for i := range cur {
			j := (i + 1) % 4
			kit.Line(c.Fore, cur[i].X, cur[i].Y, cur[j].X, cur[j].Y, th, col)
		}
		if gate {
			kit.Line(c.Fore, cur[0].X, cur[0].Y, cur[2].X, cur[2].Y, th, col)
			kit.Line(c.Fore, cur[1].X, cur[1].Y, cur[3].X, cur[3].Y, th, col)
			if !c.Mono {
				kit.Fill(c.Back, image.Rect(cur[0].X, cur[0].Y, cur[2].X, cur[2].Y), c.Tint(pal.Warn, 0.12*near))
			}
			if !c.Small() && half > float64(c.H)/10 && half < float64(c.H) {
				t := kit.TypeAtMost(max(8, int(half)/5))
				kit.TextC(c.Fore, t, words.gate, ox, oy-t.H()/2, pal.Hi)
			}
			if z < 1.0 {
				flash = math.Max(flash, 1-z)
			}
		}
		prev, havePrev = cur, true
	}
	if flash > 0 && !c.Mono {
		kit.Fill(c.Fore, c.Fore.Rect, c.Tint(pal.Warn, 0.22*flash))
	}

	// The core: the tunnel ends in light.
	if c.P >= coreAt {
		k := kit.Span(c.P, coreAt, coreAt+0.1)
		rad := int(k * float64(c.W+c.H))
		kit.Disc(c.Fore, cx, cy, rad, c.Tint(pal.Hi, 0.9))
		if !c.Small() && k > 0.4 {
			big := kit.TypeForCols(len(words.core), c.W*80/100, max(8, c.H*12/100))
			kit.TextC(c.Fore, big, words.core, cx, cy-big.H()/2, pal.BG)
		}
		return
	}

	if c.Small() {
		return
	}
	t := c.Type(7)
	foot := c.H - t.H() - c.H/30
	kit.Text(c.Fore, t, fmt.Sprintf("%s %d/%d", words.counter, min(5, base/gateEvery), 5), c.W/24, foot, pal.Accent)
	d := fmt.Sprintf("%s 0x%s", words.depth, kit.Hex(uint32(pos*1000), 4))
	kit.Text(c.Fore, t, d, c.W-c.W/24-t.Width(len(d)), foot, pal.Mid)
}
