package scene

import (
	"fmt"
	"image"
	"math"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// NetMap is a network of nodes with a route being traced hop by hop across it
// and packets crawling the links, ending on the target node going critical.
var Scene = kit.Scene{
	ID: "netmap",
	Palette: kit.Palette{
		BG: kit.RGB(0x06060F), Dim: kit.RGB(0x2A2A5A), Mid: kit.RGB(0x7B6CFF), Hi: kit.RGB(0xF0EEFF),
		Accent: kit.RGB(0xFF3C8E), Warn: kit.RGB(0xFFB347),
		Glow: kit.RGBA(0xA03CFF, 0xA0), GhostL: kit.RGB(0xFF3C8E), GhostR: kit.RGB(0x7B6CFF),
	},
	Poster: 0.66,
	Draw:   drawNetMap,
}

// netGrid is the layout: nodes sit one per cell of a jittered grid, and the
// traced route takes one node from each column.
type netGrid struct {
	pts        []image.Point
	cols, rows int
}

func (g netGrid) at(col, row int) int { return col*g.rows + row }

func layoutNet(c *kit.Canvas) netGrid {
	cols := max(3, min(6, c.W/max(24, c.U*14)))
	rows := max(2, min(4, c.H/max(24, c.U*14)))
	g := netGrid{cols: cols, rows: rows}
	mx, my := c.W/10, c.H/8
	cw, ch := (c.W-2*mx)/cols, (c.H-2*my)/rows
	for col := 0; col < cols; col++ {
		for row := 0; row < rows; row++ {
			k := uint32(g.at(col, row))
			jx := int((c.Rnd(k, 21) - 0.5) * 0.6 * float64(cw))
			jy := int((c.Rnd(k, 22) - 0.5) * 0.6 * float64(ch))
			g.pts = append(g.pts, image.Pt(mx+col*cw+cw/2+jx, my+row*ch+ch/2+jy))
		}
	}
	return g
}

func drawNetMap(c *kit.Canvas) {
	pal := c.Pal
	words := netFor(c)
	th := max(1, c.U)
	g := layoutNet(c)
	nr := max(2, min(c.W, c.H)/28)

	// second is the far link of a node: a node in the next column other than
	// the one level with it.
	second := func(a int) int {
		return g.at(a/g.rows+1, (a%g.rows+1+c.Pick(g.rows-1, uint32(a), 31))%g.rows)
	}
	type link struct{ a, b int }
	var links []link
	for col := 0; col+1 < g.cols; col++ {
		for row := 0; row < g.rows; row++ {
			a := g.at(col, row)
			links = append(links, link{a, g.at(col+1, row)}, link{a, second(a)})
		}
	}
	for _, l := range links {
		kit.Line(c.Back, g.pts[l.a].X, g.pts[l.a].Y, g.pts[l.b].X, g.pts[l.b].Y, 1, pal.Dim)
	}

	// The route: a walk along the links, one node per column.
	route := []int{g.at(0, c.Pick(g.rows, 40, 41))}
	for col := 1; col < g.cols; col++ {
		prev := route[col-1]
		if c.Pick(2, uint32(col), 43) == 0 {
			route = append(route, g.at(col, prev%g.rows))
		} else {
			route = append(route, second(prev))
		}
	}
	q := kit.Span(c.P, 0.08, 0.7) * float64(g.cols-1)

	// Packets crawling the links.
	if !c.Tiny() {
		for i := 0; i < min(len(links), 10); i++ {
			l := links[c.Pick(len(links), uint32(i), 51)]
			f := math.Mod(c.T*0.45+c.Rnd(uint32(i), 52), 1)
			x := g.pts[l.a].X + int(float64(g.pts[l.b].X-g.pts[l.a].X)*f)
			y := g.pts[l.a].Y + int(float64(g.pts[l.b].Y-g.pts[l.a].Y)*f)
			kit.Disc(c.Fore, x, y, max(1, nr/3), pal.Mid)
		}
	}

	// Nodes, then the route over them.
	for i, p := range g.pts {
		kit.Disc(c.Back, p.X, p.Y, nr, pal.BG)
		kit.Ring(c.Back, p.X, p.Y, max(0, nr-th), nr, pal.Dim)
		_ = i
	}
	for j := 0; j+1 < len(route); j++ {
		f := math.Max(0, math.Min(1, q-float64(j)))
		if f <= 0 {
			break
		}
		a, b := g.pts[route[j]], g.pts[route[j+1]]
		kit.Line(c.Fore, a.X, a.Y, a.X+int(float64(b.X-a.X)*f), a.Y+int(float64(b.Y-a.Y)*f), th+c.U/2, pal.Accent)
	}
	for j, n := range route {
		if float64(j) > q+0.001 {
			break
		}
		p := g.pts[n]
		kit.Disc(c.Fore, p.X, p.Y, nr, pal.Accent)
		kit.Disc(c.Fore, p.X, p.Y, max(1, nr/2), pal.Hi)
		if !c.Small() {
			ip := fmt.Sprintf("10.%d.%d.%d", 10+c.Pick(200, uint32(n), 61), c.Pick(250, uint32(n), 62), 1+c.Pick(250, uint32(n), 63))
			t := kit.TypeAtMost(max(8, c.H/22))
			kit.Text(c.Fore, t, ip, p.X-t.Width(len(ip))/2, p.Y+nr+c.U*2, pal.Mid)
		}
	}

	// The target goes critical once the route lands.
	if c.P >= 0.72 {
		p := g.pts[route[len(route)-1]]
		k := kit.Span(c.P, 0.72, 1)
		for w := 0; w < 3; w++ {
			f := math.Mod(c.T*0.9+float64(w)/3, 1)
			kit.Ring(c.Fore, p.X, p.Y, int(float64(nr)*(1+f*5))-th, int(float64(nr)*(1+f*5)), c.Tint(pal.Warn, 1-f))
		}
		if !c.Small() {
			t := kit.TypeForCols(len(words.verdict), c.W*80/100, max(8, c.H*9/100))
			msg := texteffect.Decrypt(words.verdict, texteffect.Progress(k*3), c.Seed)
			kit.TextC(c.Fore, t, msg, c.W/2, c.H-t.H()-c.H/14, pal.Warn)
		}
	} else if !c.Small() {
		t := kit.TypeForCols(len(words.tracing)+9, c.W*80/100, max(8, c.H*8/100))
		kit.TextC(c.Fore, t, fmt.Sprintf("%s  HOP %d/%d", words.tracing, min(g.cols, int(q)+1), g.cols), c.W/2, c.H-t.H()-c.H/14, pal.Hi)
	}
}
