package scenes

import (
	"fmt"
	"image"
)

// PunchTape is a paper tape reader: a strip of punched tape feeding past the
// read head, the light shining through each hole as it passes, and the message
// it encodes typing out below.
var PunchTape = Scene{
	ID:     "punchtape",
	Flavor: Retro,
	Palette: Palette{
		BG: RGB(0x14100A), Dim: RGB(0x5A4A30), Mid: RGB(0xE6D5A0), Hi: RGB(0xFFF4CC),
		Accent: RGB(0xFF8A2A), Warn: RGB(0xD93A2B),
		Glow: RGBA(0xFFA030, 0x80), GhostL: RGB(0x8A3A10), GhostR: RGB(0xFFD060),
	},
	Poster: 0.5,
	Draw:   drawPunchTape,
}

const tapeMessage = "CONNECT TO SENTINEL MAINFRAME AND DISABLE ALL SECURITY PROTOCOLS    "

func drawPunchTape(c *Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	stripH := max(12, c.H*32/100)
	y0 := c.H * 30 / 100
	strip := image.Rect(0, y0, c.W, y0+stripH)
	// The paper, edged so it reads as a strip and not a fill.
	Fill(c.Back, strip, pal.Mid)
	Fill(c.Back, image.Rect(0, y0, c.W, y0+th), pal.Dim)
	Fill(c.Back, image.Rect(0, y0+stripH-th, c.W, y0+stripH), pal.Dim)

	// Nine rows of holes: eight data tracks with the small sprocket row between
	// the third and fourth. Columns pass the head at colsPerSec.
	colW := max(3, stripH/9)
	off := c.T * 6.5 * float64(colW)
	headX := c.W / 2
	rowY := func(r int) int { return y0 + stripH*(2*r+1)/18 }
	first := int(off) / colW
	for idx := first; idx*colW-int(off) < c.W+colW; idx++ {
		x := idx*colW - int(off) + colW/2
		ch := tapeMessage[((idx%len(tapeMessage))+len(tapeMessage))%len(tapeMessage)]
		inHead := absInt(x-headX) < colW/2+1
		for r := 0; r < 9; r++ {
			if r == 3 { // sprocket
				Disc(c.Back, x, rowY(r), max(1, colW/6), pal.BG)
				if inHead {
					Disc(c.Fore, x, rowY(r), max(1, colW/6), pal.Hi)
				}
				continue
			}
			bit := r
			if r > 3 {
				bit = r - 1
			}
			if ch&(1<<(7-bit)) == 0 {
				continue
			}
			hr := max(1, colW*2/5)
			Disc(c.Back, x, rowY(r), hr, pal.BG)
			if inHead {
				Disc(c.Fore, x, rowY(r), hr, pal.Accent)
			}
		}
	}

	// The read head: a bar across the strip, lit from behind.
	hw := max(2, colW)
	Frame(c.Fore, image.Rect(headX-hw, y0-th*2, headX+hw, y0+stripH+th*2), th, pal.Accent)
	if !c.Mono {
		Fill(c.Fore, image.Rect(headX-hw, y0, headX+hw, y0+stripH), c.Tint(pal.Accent, 0.16))
	}

	if c.Small() {
		return
	}
	t := c.Type(8)
	// The message decoded so far, typed on from the right.
	idxHead := (int(off) + headX) / colW
	cols := max(1, (c.W-c.W/10)/t.Adv())
	var text []byte
	for i := idxHead - cols + 1; i <= idxHead; i++ {
		if i < 0 {
			continue
		}
		text = append(text, tapeMessage[i%len(tapeMessage)])
	}
	ty := y0 + stripH + max(6, c.H/12)
	Text(c.Fore, t, string(text), c.W/20, ty, pal.Hi)
	cx := c.W/20 + t.Width(len(text))
	if Blink(c.T, 0.7) {
		Fill(c.Fore, image.Rect(cx+t.Adv()/4, ty, cx+t.Adv()/4+t.GlyphW(), ty+t.H()), pal.Hi)
	}

	Text(c.Fore, t, "TAPE READER MK II", c.W/20, c.H/12, pal.Mid)
	Text(c.Fore, t, fmt.Sprintf("BLOCK %05d", idxHead), c.W-c.W/20-t.Width(11), c.H/12, pal.Accent)
	if Blink(c.T, 1.0) {
		Text(c.Fore, t, "READING", c.W/20, c.H/12+t.H()+th*2, pal.Warn)
	}
}
