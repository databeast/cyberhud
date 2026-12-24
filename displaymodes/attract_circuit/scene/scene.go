package scene

import (
	"image"
	"image/color"
	"math"

	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/display/surface/raster"
)

// Scene is the circuit scene: copper traces grow across a dark board from a
// few seed pads, branching as they go, and once they have grown, pulses of
// light run outward along them from the pads.
var Scene = kit.Scene{
	ID: "circuit",
	Palette: kit.Palette{
		BG: kit.RGB(0x0A0604), Dim: kit.RGB(0x3B2212), Mid: kit.RGB(0xC8793A), Hi: kit.RGB(0xFFE2A8),
		Accent: kit.RGB(0xFFB43C), Warn: kit.RGB(0xFF5A28),
		Glow: kit.RGBA(0xFF9632, 0x90), GhostL: kit.RGB(0xFF4A28), GhostR: kit.RGB(0xFFC84A),
	},
	Poster: 0.6,
	Draw:   drawCircuit,
}

// The show's timing, in seconds into the run.
const (
	// growStart is when the first trace starts to grow: after the entrance.
	growStart = 1.0
	// growSeconds is how long the board takes to grow, at most. A short run
	// spends under half of itself growing; the rest is the board at work.
	growSeconds = 10.0
	// heatTicks is how long freshly laid copper glows.
	heatTicks = 5.0
	// pulseSpeed is how fast a pulse runs, in grid cells a second; pulseLen
	// how long it is, in cells.
	pulseSpeed = 16.0
	pulseLen   = 6.0
)

// growth is how much of the board has grown, 0..1.
func growth(c *kit.Canvas) float64 {
	if c.P <= 0 {
		return 0
	}
	run := c.T / c.P
	return kit.Span(c.T, growStart, growStart+math.Min(growSeconds, 0.45*run))
}

// cellSize is the grid pitch in pixels: fine enough to leave room for routing,
// coarse enough that a trace is a few pixels wide.
func cellSize(c *kit.Canvas) int {
	if min(c.W, c.H) < 48 {
		return 2
	}
	return max(4, min(c.W, c.H)/30)
}

// pulseAt is how brightly a pulse lights a node, 0..1. Each root pad sends a
// pulse out now and then, at its own rhythm; it runs outward one cell at a
// time, so the node's depth decides when it arrives.
func pulseAt(c *kit.Canvas, root, depth int) float64 {
	period := 1.4 + 1.2*c.Rnd(uint32(root), 12)
	t0 := period * c.Rnd(uint32(root), 11)
	k := math.Floor((c.T - t0 - float64(depth)/pulseSpeed) / period)
	if k < 0 {
		return 0
	}
	delta := (c.T-t0-k*period)*pulseSpeed - float64(depth)
	if delta < 0 || delta >= pulseLen {
		return 0
	}
	return 1 - delta/pulseLen
}

// trace draws a segment of copper, dotted on a panel whose traces are one
// pixel wide and white, where lit and unlit would otherwise look the same.
func trace(img *image.RGBA, x0, y0, x1, y1, th int, col color.RGBA, dotted bool) {
	if !dotted {
		kit.Line(img, x0, y0, x1, y1, th, col)
		return
	}
	raster.Walk(x0, y0, x1, y1, func(x, y int) bool {
		if (x+y)&1 == 0 {
			kit.Plot(img, x, y, col)
		}
		return true
	})
}

// padRadius is the radius of a pad, 0 for the single pixel of a tiny panel.
func padRadius(cell int) int {
	if cell < 4 {
		return 0
	}
	return max(1, cell*5/12)
}

// pad draws a pad: a ring with a hole for a pad big enough to have one, else
// a disc, a small square or a single pixel.
func pad(img *image.RGBA, cx, cy, pr int, col color.RGBA) {
	switch {
	case pr <= 0:
		kit.Plot(img, cx, cy, col)
	case pr == 1:
		kit.Fill(img, image.Rect(cx-1, cy-1, cx+2, cy+2), col)
	case pr >= 3:
		kit.Ring(img, cx, cy, pr/2, pr, col)
	default:
		kit.Disc(img, cx, cy, pr, col)
	}
}

func drawCircuit(c *kit.Canvas) {
	pal := c.Pal
	cell := cellSize(c)
	cols, rows := max(3, c.W/cell), max(3, c.H/cell)
	b := grow(cols, rows, c.Seed)
	ox, oy := (c.W-(cols-1)*cell)/2, (c.H-(rows-1)*cell)/2
	xy := func(n node) (int, int) { return ox + n.x*cell, oy + n.y*cell }

	gt := growth(c) * float64(b.ticks)
	th := max(1, cell/4)
	litTh := th
	if c.Mono && th > 1 {
		litTh = th + 2
	}
	dotted := c.Mono && th == 1
	pr := padRadius(cell)
	copper := c.Mix(pal.BG, pal.Mid, 0.65)
	padCol := c.Mix(pal.BG, pal.Mid, 0.9)

	// seg is the part of the segment into node n that has grown, and how far
	// along n's tip is: 0 when the trace has not reached it yet.
	seg := func(n node) (x0, y0, x1, y1 int, s float64) {
		p := b.nodes[n.parent]
		x0, y0 = xy(p)
		x1, y1 = xy(n)
		s = math.Max(0, math.Min(1, gt-float64(n.birth-1)))
		return x0, y0, x0 + int(math.Round(s*float64(x1-x0))), y0 + int(math.Round(s*float64(y1-y0))), s
	}

	// Unlit copper, on the backdrop.
	for _, n := range b.nodes {
		if n.parent < 0 {
			continue
		}
		x0, y0, x1, y1, s := seg(n)
		if s > 0 {
			trace(c.Back, x0, y0, x1, y1, th, copper, dotted)
		}
	}
	// Pads, once their trace has reached them.
	for _, n := range b.nodes {
		if !n.pad || gt < float64(n.birth) {
			continue
		}
		cx, cy := xy(n)
		if pr >= 3 {
			kit.Disc(c.Back, cx, cy, pr/2, pal.BG)
		}
		pad(c.Back, cx, cy, pr, padCol)
	}

	// Lit copper, on the glowing layer: the glow of fresh growth, and the
	// pulses running out from the roots along what has grown.
	for _, n := range b.nodes {
		age := gt - float64(n.birth)
		heat := 0.0
		if age < heatTicks {
			heat = 0.8 * (1 - math.Max(0, age)/heatTicks)
		}
		v := 0.0
		if age >= 0 {
			v = pulseAt(c, n.root, n.depth)
		}
		lv := math.Max(v, heat)
		if lv < 0.02 || (c.Mono && lv < 0.3) {
			continue
		}
		col := c.Tint(c.Mix(pal.Accent, pal.Hi, lv), 0.3+0.7*lv)
		if n.parent >= 0 {
			x0, y0, x1, y1, s := seg(n)
			if s > 0 {
				trace(c.Fore, x0, y0, x1, y1, litTh, col, false)
			}
		}
		if n.pad && age >= 0 {
			cx, cy := xy(n)
			pad(c.Fore, cx, cy, pr, col)
		}
	}
}
