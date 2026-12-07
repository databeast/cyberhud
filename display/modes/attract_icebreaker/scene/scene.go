package scene

import (
	"fmt"
	"image"
	"math"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// ICEBreaker is a layered network of defences with a breaker program working
// through it: each layer in turn goes hostile red, cracks, and turns over to
// the intruder, until the core falls.
var Scene = kit.Scene{
	ID: "icebreaker",
	Palette: kit.Palette{
		BG: kit.RGB(0x05050C), Dim: kit.RGB(0x23265A), Mid: kit.RGB(0x6C7BFF), Hi: kit.RGB(0xEEF0FF),
		Accent: kit.RGB(0x4DF09A), Warn: kit.RGB(0xFF3B4E),
		Glow: kit.RGBA(0x6C7BFF, 0xA0), GhostL: kit.RGB(0xFF3B4E), GhostR: kit.RGB(0x4DF09A),
	},
	Poster: 0.45,
	Draw:   drawICEBreaker,
}

// iceSizes is how many nodes each layer has: the entry, three layers of ICE,
// and the core.
var iceSizes = []int{3, 5, 6, 5, 1}

func drawICEBreaker(c *kit.Canvas) {
	pal := c.Pal
	words := iceFor(c)
	th := max(1, c.U)
	mx, my := c.W/10, c.H/9
	nr := max(2, min(c.W/22, c.H/24))
	layers := len(iceSizes)

	pos := func(l, j int) image.Point {
		n := iceSizes[l]
		x := mx + l*(c.W-2*mx)/(layers-1)
		y := my + (2*j+1)*(c.H-2*my)/(2*n)
		jy := int((c.Rnd(uint32(l*10+j), 5) - 0.5) * 0.3 * float64(c.H-2*my) / float64(n))
		return image.Pt(x, y+jy)
	}

	// q is how far the breaker is through the three layers of ICE.
	q := kit.Span(c.P, 0.1, 0.78) * 3
	cur := int(q)
	f := q - float64(cur)
	done := c.P >= 0.8
	// state: 0 holding, 1 under attack, 2 turned.
	state := func(l int) int {
		switch {
		case l == 0:
			return 2
		case l == layers-1:
			if done {
				return 2
			}
			return 0
		case q >= 3 || l-1 < cur:
			return 2
		case l-1 == cur:
			return 1
		}
		return 0
	}

	// Links between neighbouring layers.
	for l := 0; l+1 < layers; l++ {
		for a := 0; a < iceSizes[l]; a++ {
			for b := 0; b < iceSizes[l+1]; b++ {
				p, r := pos(l, a), pos(l+1, b)
				if state(l) == 2 && state(l+1) == 2 {
					kit.Line(c.Fore, p.X, p.Y, r.X, r.Y, 1, pal.Accent)
				} else {
					kit.Line(c.Back, p.X, p.Y, r.X, r.Y, 1, pal.Dim)
				}
			}
		}
	}
	// Signals crawling the links.
	if !c.Tiny() {
		for i := 0; i < 16; i++ {
			l := c.Pick(layers-1, uint32(i), 71)
			p := pos(l, c.Pick(iceSizes[l], uint32(i), 72))
			r := pos(l+1, c.Pick(iceSizes[l+1], uint32(i), 73))
			t := math.Mod(c.T*0.8+c.Rnd(uint32(i), 74), 1)
			col := pal.Mid
			if state(l) == 2 && state(l+1) == 2 {
				col = pal.Hi
			}
			kit.Disc(c.Fore, p.X+int(float64(r.X-p.X)*t), p.Y+int(float64(r.Y-p.Y)*t), max(1, nr/3), col)
		}
	}

	// Nodes.
	for l := 0; l < layers; l++ {
		for j := 0; j < iceSizes[l]; j++ {
			p := pos(l, j)
			switch state(l) {
			case 2:
				kit.Disc(c.Fore, p.X, p.Y, nr, pal.Accent)
				kit.Disc(c.Fore, p.X, p.Y, max(1, nr/2), pal.Hi)
			case 1:
				pulse := 1.35 + 0.25*math.Sin(c.T*9+float64(j))
				kit.Disc(c.Fore, p.X, p.Y, nr, pal.Warn)
				kit.Ring(c.Fore, p.X, p.Y, max(0, int(float64(nr)*pulse)-th), int(float64(nr)*pulse), pal.Warn)
				// Cracks spreading from the node as the breaker bites.
				if !c.Small() {
					for k := 0; k < 5; k++ {
						a := c.Rnd(uint32(l*10+j), uint32(k)) * 2 * math.Pi
						n := float64(nr) * (0.6 + 2.6*f)
						kit.Line(c.Fore, p.X, p.Y, p.X+int(math.Cos(a)*n), p.Y+int(math.Sin(a)*n), th, pal.Accent)
					}
				}
			default:
				kit.Disc(c.Back, p.X, p.Y, nr, pal.BG)
				kit.Ring(c.Fore, p.X, p.Y, max(0, nr-th), nr, pal.Mid)
			}
		}
	}

	// The breaker's beam: a bar down the layer it is working on.
	if cur < 3 && q < 3 && c.P > 0.1 && !c.Tiny() {
		x := pos(cur+1, 0).X
		h := int(f * float64(c.H-2*my))
		kit.Fill(c.Fore, image.Rect(x-th, c.H/2-h/2, x+th, c.H/2+h/2), c.Tint(pal.Accent, 0.8))
	}

	if c.Small() {
		return
	}
	t := c.Type(8)
	kit.Text(c.Fore, t, words.program, mx/2, c.H/40+1, pal.Mid)
	var msg string
	switch {
	case done:
		msg = words.done
	case q < 3 && c.P > 0.1:
		msg = fmt.Sprintf("%s %d/3 :: %s %3d%%", words.layer, cur+1, words.verb, int(f*100))
	default:
		msg = words.handshake
	}
	col := pal.Warn
	if done {
		col = pal.Accent
	}
	kit.TextC(c.Fore, t, msg, c.W/2, c.H-t.H()-c.H/30, col)
}
