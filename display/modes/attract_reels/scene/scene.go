package scene

import (
	"fmt"
	"image"
	"math"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// Reels is a tape deck: two reels turning as the tape runs from one to the
// other, a counter, and a level meter dancing beneath.
var Scene = kit.Scene{
	ID: "reels",
	Palette: kit.Palette{
		BG: kit.RGB(0x120D08), Dim: kit.RGB(0x4A3A28), Mid: kit.RGB(0xC9A56B), Hi: kit.RGB(0xFFE2A8),
		Accent: kit.RGB(0xFF8A2A), Warn: kit.RGB(0xD93A2B),
		Glow: kit.RGBA(0xFF9A00, 0x90), GhostL: kit.RGB(0x8A3A10), GhostR: kit.RGB(0xFFD060),
	},
	Poster: 0.4,
	Draw:   drawReels,
}

func drawReels(c *kit.Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	// The deck's window.
	win := image.Rect(c.U, c.U, c.W-c.U, c.H-c.U)
	kit.Box(c.Back, win, th, pal.Dim)

	cy := c.H * 40 / 100
	r := max(2, min(c.W*21/100, c.H*20/100))
	cx1, cx2 := c.W*27/100, c.W*73/100
	// The tape moves from the left reel to the right: the left pack shrinks.
	rl := int(float64(r) * (1 - 0.45*c.P))
	rr := int(float64(r) * (0.55 + 0.45*c.P))
	hub := max(1, r*38/100)

	for i, pack := range []struct{ cx, rad int }{{cx1, rl}, {cx2, rr}} {
		if c.Mono {
			kit.Ring(c.Fore, pack.cx, cy, max(0, pack.rad-th), pack.rad, pal.Mid)
		} else {
			kit.Disc(c.Back, pack.cx, cy, pack.rad, c.Mix(pal.BG, pal.Dim, 0.55))
			kit.Ring(c.Fore, pack.cx, cy, max(0, pack.rad-th), pack.rad, pal.Dim)
		}
		kit.Ring(c.Fore, pack.cx, cy, max(0, hub-th), hub, pal.Mid)
		spin := c.T * 2.2
		if i == 1 {
			spin = c.T * 2.2 * float64(rl) / float64(max(1, rr)) // the fuller reel turns slower
		}
		for k := 0; k < 6; k++ {
			a := spin + float64(k)*math.Pi/3
			kit.Line(c.Fore, pack.cx, cy,
				pack.cx+int(math.Round(math.Cos(a)*float64(hub-1))),
				cy+int(math.Round(math.Sin(a)*float64(hub-1))), th, pal.Hi)
		}
		kit.Disc(c.Fore, pack.cx, cy, max(1, hub/5), pal.Hi)
	}

	// Tape: off each pack's underside, around two guide posts.
	py := cy + r*13/10
	p1x, p2x := c.W*40/100, c.W*60/100
	kit.Line(c.Fore, cx1, cy+rl, p1x, py, th, pal.Mid)
	kit.Line(c.Fore, p1x, py, p2x, py, th, pal.Mid)
	kit.Line(c.Fore, p2x, py, cx2, cy+rr, th, pal.Mid)
	kit.Disc(c.Fore, p1x, py, max(1, c.U*2), pal.Hi)
	kit.Disc(c.Fore, p2x, py, max(1, c.U*2), pal.Hi)

	if c.Tiny() {
		return
	}
	// Meter: each channel a stack of blocks, hotter at the top.
	meterTop := c.H * 79 / 100
	meterBot := c.H - c.H*8/100
	bars := max(4, min(24, c.W/(c.U*5+2)))
	bw := max(1, (c.W-c.W/8)/bars-max(1, c.U))
	x0 := (c.W - bars*(bw+max(1, c.U))) / 2
	block := max(2, c.U*3)
	levels := max(1, (meterBot-meterTop)/block)
	for i := 0; i < bars; i++ {
		v := 0.5 + 0.3*math.Sin(c.T*3+float64(i)*0.9) + 0.2*math.Sin(c.T*7.3+float64(i)*2.1)
		v = math.Max(0.05, math.Min(1, v*(0.75+0.25*math.Sin(c.T*0.7))))
		lit := int(math.Round(v * float64(levels)))
		for l := 0; l < levels; l++ {
			col := pal.Dim
			if l < lit {
				switch f := float64(l) / float64(levels); {
				case f > 0.82:
					col = pal.Warn
				case f > 0.6:
					col = pal.Accent
				default:
					col = pal.Mid
				}
			}
			if col == pal.Dim && c.Mono {
				continue
			}
			x := x0 + i*(bw+max(1, c.U))
			y := meterBot - (l+1)*block
			dst := c.Back
			if l < lit {
				dst = c.Fore
			}
			kit.Fill(dst, image.Rect(x, y, x+bw, y+block-max(1, c.U)), col)
		}
	}
	if c.Small() {
		return
	}
	// Counter and label.
	t := kit.TypeAtMost(max(8, c.H*9/100))
	secs := int(c.T * 3)
	kit.Text(c.Fore, t, fmt.Sprintf("%04d:%02d", secs/60, secs%60), c.W*8/100, c.H*9/100, pal.Hi)
	kit.Text(c.Fore, t, "PLAY", c.W*60/100, c.H*9/100, pal.Accent)
	if kit.Blink(c.T, 1.2) {
		kit.Text(c.Fore, t, "REC", c.W*82/100, c.H*9/100, pal.Warn)
	}
	label := kit.TypeAtMost(max(8, c.H*6/100))
	kit.Text(c.Fore, label, labelFor(c), c.W*8/100, c.H*69/100, pal.Mid)
}
