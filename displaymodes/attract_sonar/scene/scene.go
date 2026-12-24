package scene

import (
	"fmt"
	"image"
	"math"

	kit "github.com/databeast/cyberhud/display/attractkit"
)

// Scene is the sonar scene: a round scope with range rings, a sweep arm
// turning clockwise with a fading wake, and contacts that light as the arm
// crosses them and fade until it comes round again. Late in the run one
// contact, closing, is locked.
var Scene = kit.Scene{
	ID: "sonar",
	Palette: kit.Palette{
		BG: kit.RGB(0x030A06), Dim: kit.RGB(0x123A22), Mid: kit.RGB(0x2FD06A), Hi: kit.RGB(0xD8FFE4),
		Accent: kit.RGB(0xFFD23A), Warn: kit.RGB(0xFF4D3A),
		Glow: kit.RGBA(0x2FD06A, 0x90), GhostL: kit.RGB(0xFF4D3A), GhostR: kit.RGB(0xB8FF70),
	},
	Poster: 0.72,
	Draw:   drawSonar,
}

const (
	// turn is the seconds the arm takes for one revolution.
	turn = 4.0
	// lockAt is how far through the run the closing contact is locked.
	lockAt = 0.6
	// wake is the angle, in radians, the arm's fading wake trails behind it.
	wake  = 1.2
	twoPi = 2 * math.Pi
)

// contact is one blip on the scope: its bearing (radians, clockwise from three
// o'clock, as the canvas measures angles) and range as a fraction of the
// scope's radius.
type contact struct {
	theta, rng float64
}

// contacts are the scope's blips at progress p; the first is the one that is
// locked, and it closes as the run goes on.
func contacts(c *kit.Canvas, n int, p float64) []contact {
	out := make([]contact, n)
	for k := range out {
		out[k] = contact{
			theta: c.Rnd(uint32(k), 1)*twoPi - math.Pi,
			rng:   0.25 + 0.65*c.Rnd(uint32(k), 2),
		}
	}
	out[0].rng = 0.85 - 0.3*p
	return out
}

// wrap is a reduced to 0..2pi.
func wrap(a float64) float64 {
	a = math.Mod(a, twoPi)
	if a < 0 {
		a += twoPi
	}
	return a
}

// bearing is the compass bearing of angle theta, in whole degrees, north up.
func bearing(theta float64) int {
	return int(wrap(theta+math.Pi/2) * 180 / math.Pi)
}

func drawSonar(c *kit.Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	text := !c.Small()

	// The scope's place: between the header and the footer, or the whole
	// panel when it is too small for text.
	var t kit.Type
	margin := max(th*2, c.W/25)
	top, bot := 0, c.H
	var hy, fy int
	if text {
		t = c.Type(8)
		hy = max(th*2, c.H/25)
		fy = c.H - t.H() - c.H/40
		top, bot = hy+t.H()+th*2, fy-th*2
	}
	cx, cy := c.W/2, (top+bot)/2
	r := min((bot-top)/2, c.W/2) - max(1, th)
	if text {
		r = min((bot-top)/2, c.W/2-margin)
	}
	if r < 2 {
		return
	}

	n := 6
	switch {
	case c.Tiny():
		n = 3
	case c.Small() || r < 40:
		n = 4
	}
	cs := contacts(c, n, c.P)

	// The arm turns clockwise from twelve o'clock.
	a := -math.Pi/2 + c.T*twoPi/turn

	// The wake, brightest next to the arm. Mono panels have no dim to fade
	// through, so they get the arm alone.
	if !c.Mono {
		const steps = 18
		d := wake / steps
		for s := 0; s < steps; s++ {
			f := 1 - float64(s)/steps
			col := c.Mix(pal.BG, pal.Mid, 0.4*f*f)
			kit.Arc(c.Back, cx, cy, 0, r, a-float64(s+1)*d, a-float64(s)*d, col)
		}
	}

	// The scope: range rings, crosshair and, where there is room, compass ticks.
	ring := func(rr int) { kit.Ring(c.Back, cx, cy, max(0, rr-th), rr, pal.Dim) }
	ring(r)
	if c.Mono {
		ring(r / 2)
		for k := 0; k < 4; k++ {
			ang := float64(k) * math.Pi / 2
			kit.Line(c.Back, cx+int(math.Cos(ang)*float64(r)), cy+int(math.Sin(ang)*float64(r)),
				cx+int(math.Cos(ang)*float64(r-th*3)), cy+int(math.Sin(ang)*float64(r-th*3)), th, pal.Dim)
		}
	} else {
		ring(r * 2 / 3)
		ring(r / 3)
		kit.Line(c.Back, cx-r, cy, cx+r, cy, th, pal.Dim)
		kit.Line(c.Back, cx, cy-r, cx, cy+r, th, pal.Dim)
		if !c.Small() {
			for k := 0; k < 36; k++ {
				ang := float64(k) * math.Pi / 18
				l := th * 2
				if k%3 == 0 {
					l = th * 4
				}
				kit.Line(c.Back, cx+int(math.Cos(ang)*float64(r)), cy+int(math.Sin(ang)*float64(r)),
					cx+int(math.Cos(ang)*float64(r-l)), cy+int(math.Sin(ang)*float64(r-l)), th, pal.Dim)
			}
		}
	}

	// The arm.
	kit.Line(c.Fore, cx, cy, cx+int(math.Cos(a)*float64(r)), cy+int(math.Sin(a)*float64(r)), th, pal.Hi)
	kit.Disc(c.Fore, cx, cy, max(1, th), pal.Hi)

	// The contacts: none until the arm first crosses them, then lit and
	// fading until it comes round again.
	br := max(1, th*2)
	first := func(k int) float64 { return wrap(cs[k].theta+math.Pi/2) / twoPi * turn }
	found := 0
	locked := c.P >= lockAt
	for k, ct := range cs {
		if c.T < first(k) {
			continue
		}
		found++
		x := cx + int(math.Cos(ct.theta)*ct.rng*float64(r))
		y := cy + int(math.Sin(ct.theta)*ct.rng*float64(r))
		since := wrap(a-ct.theta) / twoPi
		b := math.Pow(1-since, 1.5)
		if k == 0 && locked {
			b = 1
		}
		if b < 0.08 || (c.Mono && b < 0.2) {
			continue
		}
		col := c.Mix(pal.Dim, pal.Hi, b)
		size := br
		if since < 0.08 {
			size = br + th
		}
		if k == 0 && locked {
			col = pal.Warn
		}
		kit.Disc(c.Fore, x, y, size, col)
		if k == 0 && locked && (c.Small() || kit.Blink(c.T, 0.6)) {
			g := br*3 + th
			kit.Box(c.Fore, image.Rect(x-g, y-g, x+g, y+g), th, pal.Warn)
		}
	}

	if !text {
		return
	}

	pick := func(avail int, opts ...string) string {
		for _, o := range opts {
			if t.Width(len(o)) <= avail {
				return o
			}
		}
		return opts[len(opts)-1]
	}

	// Header: the instrument, and how many contacts it holds.
	count := fmt.Sprintf("CONTACTS %02d", found)
	if t.Width(len(count))+t.Width(len("SONAR"))+t.Adv()*2 > c.W-2*margin {
		count = fmt.Sprintf("C %02d", found)
	}
	kit.Text(c.Fore, t, count, c.W-margin-t.Width(len(count)), hy, pal.Hi)
	if t.Width(len("SONAR"))+t.Width(len(count))+t.Adv()*2 <= c.W-2*margin {
		kit.Text(c.Fore, t, "SONAR", margin, hy, pal.Mid)
	}

	// Footer: scanning, then the lock and where the target is.
	if !locked {
		kit.TextC(c.Fore, t, pick(c.W-2*margin, "SCANNING", "SCAN"), c.W/2, fy, pal.Mid)
	} else if kit.Blink(c.T, 0.9) {
		tg := cs[0]
		brg, rng := bearing(tg.theta), tg.rng*10
		msg := pick(c.W-2*margin,
			fmt.Sprintf("TARGET LOCKED BRG %03d RNG %.1f", brg, rng),
			fmt.Sprintf("LOCK BRG %03d RNG %.1f", brg, rng),
			fmt.Sprintf("LOCK %03d", brg),
			"LOCK")
		kit.TextC(c.Fore, t, msg, c.W/2, fy, pal.Warn)
	}

	// A wide panel has room beside the scope for the contact list.
	rowH := t.H() + th*2
	listW := t.Width(len("C1 BRG 000 RNG 0.0"))
	if cx-r-margin*2 >= listW {
		row := 0
		for k, ct := range cs {
			if c.T < first(k) || top+(row+1)*rowH > bot {
				continue
			}
			col := pal.Mid
			if k == 0 && locked {
				col = pal.Warn
			}
			kit.Text(c.Fore, t, fmt.Sprintf("C%d BRG %03d RNG %.1f", k+1, bearing(ct.theta), ct.rng*10),
				margin, top+row*rowH, col)
			row++
		}
	}
}
