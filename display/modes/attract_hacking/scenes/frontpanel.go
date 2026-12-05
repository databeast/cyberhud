package scenes

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// FrontPanel is a mainframe operator console: banks of LEDs counting and
// chasing, a row of toggle switches flipping, status lamps, and the RUN lamp
// giving way to HALT when the program ends.
var FrontPanel = Scene{
	ID:     "frontpanel",
	Flavor: Retro,
	Palette: Palette{
		BG: RGB(0x0E0E11), Dim: RGB(0x3A3A42), Mid: RGB(0xB4B4BE), Hi: RGB(0xF4F4F8),
		Accent: RGB(0xFFB000), Warn: RGB(0xFF3B2E),
		Glow: RGBA(0xFF5A30, 0x98), GhostL: RGB(0x8A2A1A), GhostR: RGB(0xFFC060),
	},
	Poster: 0.5,
	Draw:   drawFrontPanel,
}

// haltAt is how far through the run the program ends.
const haltAt = 0.84

var (
	ledRed   = RGB(0xFF4030)
	ledGreen = RGB(0x58E070)
)

func drawFrontPanel(c *Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	halted := c.P >= haltAt
	tt := c.T
	if halted && c.P > 0 {
		tt = c.T * haltAt / c.P
	}
	lit := func(col color.RGBA) color.RGBA {
		if c.Mono {
			return pal.Hi
		}
		return col
	}

	// The plate, its bezel and four screws.
	Fill(c.Back, image.Rect(0, 0, c.W, c.H), c.Mix(pal.BG, pal.Dim, 0.3))
	Frame(c.Back, image.Rect(th, th, c.W-th, c.H-th), th, pal.Dim)
	if !c.Small() {
		for _, p := range []image.Point{{c.W / 24, c.H / 18}, {c.W - c.W/24, c.H / 18}, {c.W / 24, c.H - c.H/18}, {c.W - c.W/24, c.H - c.H/18}} {
			Disc(c.Back, p.X, p.Y, max(2, c.U*2), pal.Dim)
		}
	}

	bits := 16
	if c.W < 96 {
		bits = 8
	}
	sp := float64(c.W) * 0.84 / float64(bits)
	x0 := float64(c.W) * 0.08
	r := max(2, min(int(sp*0.32), c.H*5/100))
	bitX := func(i int) int { return int(x0 + sp*(float64(i)+0.5)) }

	led := func(x, y int, on bool, col color.RGBA) {
		if on {
			Disc(c.Fore, x, y, r, lit(col))
			return
		}
		Disc(c.Back, x, y, r, c.Mix(pal.BG, pal.Dim, 0.4))
		Ring(c.Back, x, y, max(0, r-th), r, pal.Dim)
	}

	// Address bank: a Gray-coded counter.
	cnt := int(tt * 7)
	addr := uint32(cnt) ^ uint32(cnt>>1)
	yA := c.H * 33 / 100
	for i := 0; i < bits; i++ {
		led(bitX(i), yA, addr>>(bits-1-i)&1 == 1, ledRed)
	}
	// Data bank: bytes that look like they mean something.
	yD := c.H * 52 / 100
	data := texteffect.Hash(c.Seed, uint32(cnt/2), 5)
	for i := 0; i < 8; i++ {
		led(bitX(bits/2-4+i), yD, data>>(7-i)&1 == 1, pal.Accent)
	}
	// A scanner sweeping to and fro, with a tail.
	yS := c.H * 65 / 100
	head := int(math.Round(math.Abs(math.Mod(tt*9, float64(2*(bits-1))) - float64(bits-1))))
	for i := 0; i < bits; i++ {
		led(bitX(i), yS, absInt(i-head) <= 0 || (absInt(i-head) == 1 && Blink(tt, 0.1)), ledRed)
	}

	// Switches: levers that flip now and then, each on its own beat.
	yW := c.H * 84 / 100
	sw, sh := max(3, int(sp*0.45)), max(4, c.H*7/100)
	for i := 0; i < bits; i++ {
		up := texteffect.Hash(c.Seed, uint32(i), uint32(tt*0.5)+uint32(i)%3)&1 == 1
		x := bitX(i)
		Fill(c.Back, image.Rect(x-sw/2, yW-sh/2, x+sw/2, yW+sh/2), pal.BG)
		Frame(c.Back, image.Rect(x-sw/2, yW-sh/2, x+sw/2, yW+sh/2), th, pal.Dim)
		ly, col := yW+sh*8/10, pal.Mid
		if up {
			ly, col = yW-sh*8/10, pal.Hi
		}
		Line(c.Fore, x, yW, x, ly, max(1, sw/3), col)
		Disc(c.Fore, x, ly, max(1, sw/3), col)
	}

	// Status lamps.
	lampY := c.H * 14 / 100
	lamps := []struct {
		on  bool
		col color.RGBA
		tag string
	}{
		{!halted, ledGreen, "RUN"},
		{!halted && Blink(tt, 0.7), pal.Accent, "PAR"},
		{halted && Blink(c.T, 0.8), pal.Warn, "HALT"},
	}
	for i, l := range lamps {
		x := c.W*62/100 + i*c.W*12/100
		led(x, lampY, l.on, l.col)
		if !c.Small() {
			t := c.Type(5)
			TextC(c.Fore, t, l.tag, x, lampY+r+th*2, pal.Mid)
		}
	}

	if c.Small() {
		return
	}
	t := c.Type(6)
	Text(c.Fore, t, "KENBAK-2", c.W*8/100, lampY-t.H()/2, pal.Hi)
	Text(c.Fore, t, "OPERATOR CONSOLE", c.W*8/100, lampY+t.H()/2+th*2, pal.Mid)
	Text(c.Fore, t, "ADDRESS", c.W*8/100, yA-r-t.H()-th, pal.Mid)
	Text(c.Fore, t, "DATA", c.W*8/100, yD-r-t.H()-th, pal.Mid)
	Text(c.Fore, t, fmt.Sprintf("0o%06o", addr&0xFFFF), c.W-c.W/12-t.Width(8), yA-r-t.H()-th, pal.Accent)
	if halted {
		TextC(c.Fore, t, "PROGRAM COMPLETE", c.W/2, c.H*93/100, pal.Accent)
	}
}
