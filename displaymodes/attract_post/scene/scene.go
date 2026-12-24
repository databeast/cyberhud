package scene

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	kit "github.com/databeast/cyberhud/display/attractkit"
)

// Scene is the boot POST scene: a firmware banner, a memory test counting up,
// a roll call of devices each answering in turn, a beep, then the loader
// starting the system. A panel too small for text shows the same sequence as
// a grid of lights.
var Scene = kit.Scene{
	ID: "post",
	Palette: kit.Palette{
		BG: kit.RGB(0x050506), Dim: kit.RGB(0x5A5A66), Mid: kit.RGB(0xC4C4CC), Hi: kit.RGB(0xFFFFFF),
		Accent: kit.RGB(0x55FF55), Warn: kit.RGB(0xFF5555),
		Glow: kit.RGBA(0xC4C4CC, 0x70), GhostL: kit.RGB(0xFF5555), GhostR: kit.RGB(0x9AB0FF),
	},
	Poster: 0.78,
	Draw:   drawPost,
}

// The run's timeline, as fractions.
const (
	bannerAt  = 0.04
	memFrom   = 0.10
	memTo     = 0.45
	devFrom   = 0.48
	devEvery  = 0.05
	devAnswer = 0.035
	beepFrom  = 0.80
	beepTo    = 0.84
	bootAt    = 0.84
	loaderAt  = 0.88
	startAt   = 0.93
)

// row is one line of the screen: its text, and optionally a tail aligned to the
// right edge.
type row struct {
	text    string
	col     color.RGBA
	tail    string
	tailCol color.RGBA
}

// screen is the rows the machine has printed by progress p, at second t of the
// run.
func screen(c *kit.Canvas, m Machine, p, t float64) []row {
	pal := c.Pal
	var rows []row
	if p < bannerAt {
		return rows
	}
	rows = append(rows,
		row{text: m.Banner, col: pal.Hi},
		row{text: m.Copyright, col: pal.Mid},
		row{},
		row{text: "CPU : " + m.CPU, col: pal.Mid},
	)
	if p < memFrom {
		return rows
	}
	count := int(float64(m.RAMKB)*kit.Span(p, memFrom, memTo)) &^ 0x3FF
	mem := row{text: fmt.Sprintf("MEMORY TEST : %dK", count), col: pal.Mid}
	if p >= memTo {
		mem.text = fmt.Sprintf("MEMORY TEST : %dK", m.RAMKB)
		mem.tail, mem.tailCol = "OK", pal.Accent
	}
	rows = append(rows, mem)
	if p < devFrom {
		return rows
	}
	rows = append(rows, row{})
	dots := strings.Repeat(".", 1+int(t*5)%3)
	for i, d := range m.Devices {
		at := devFrom + float64(i)*devEvery
		switch {
		case p < at:
		case p < at+devAnswer:
			rows = append(rows, row{text: d.Label, col: pal.Mid, tail: dots, tailCol: pal.Mid})
		case d.Result == "":
			rows = append(rows, row{text: d.Label, col: pal.Mid, tail: "NONE", tailCol: pal.Dim})
		default:
			rows = append(rows, row{text: d.Label, col: pal.Mid, tail: d.Result, tailCol: pal.Accent})
		}
	}
	if p < bootAt {
		return rows
	}
	rows = append(rows, row{}, row{text: "BOOTING FROM " + m.Boot + "...", col: pal.Hi})
	if p >= loaderAt {
		rows = append(rows, row{text: "LOADING " + m.Loader + dots, col: pal.Hi})
	}
	if p >= startAt {
		rows = append(rows, row{text: "STARTING SYSTEM", col: pal.Accent})
	}
	return rows
}

func drawPost(c *kit.Canvas) {
	if c.Small() {
		drawLights(c)
		return
	}
	pal := c.Pal
	th := max(1, c.U)
	t := c.Type(6)
	margin := max(th*2, c.W/30)
	lineH := t.H() + th
	fit := max(1, (c.H-2*margin)/lineH)

	rows := screen(c, Fiction, c.P, c.T)
	if len(rows) > fit {
		rows = rows[len(rows)-fit:]
	}
	for i, r := range rows {
		y := margin + i*lineH
		kit.Text(c.Fore, t, r.text, margin, y, r.col)
		if r.tail != "" {
			x := c.W - margin - t.Width(len(r.tail))
			x = max(x, margin+t.Width(len(r.text))+t.Adv())
			kit.Text(c.Fore, t, r.tail, x, y, r.tailCol)
		}
	}

	// The cursor sits after the last line.
	if len(rows) > 0 && kit.Blink(c.T, 0.8) {
		last := rows[len(rows)-1]
		x := margin
		if last.text != "" && last.tail == "" {
			x += t.Width(len(last.text)) + t.Adv()/2
		}
		kit.Fill(c.Fore, image.Rect(x, margin+(len(rows)-1)*lineH, x+t.GlyphW(), margin+(len(rows)-1)*lineH+t.H()), pal.Hi)
	}

	// The speaker.
	if c.P >= beepFrom && c.P < beepTo {
		beep := "*BEEP*"
		if t.Width(len(beep)) <= c.W-2*margin-t.Width(12) {
			kit.Text(c.Fore, t, beep, c.W-margin-t.Width(len(beep)), margin, pal.Accent)
		}
	}
}

// drawLights is the sequence on a panel too small for text: memory cells
// lighting at random as they are tested, a row of device lamps answering one
// by one, a flash for the beep, then every cell going green as the system
// loads.
func drawLights(c *kit.Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	pitch := max(2, min(c.W, c.H)/8)
	cols, rows := (c.W-th*2)/pitch, (c.H-th*2)/pitch
	if cols < 1 || rows < 2 {
		return
	}
	x0 := (c.W - cols*pitch) / 2
	y0 := (c.H - rows*pitch) / 2
	cell := max(1, pitch-1)

	mem := kit.Span(c.P, memFrom, memTo)
	devs := kit.Span(c.P, devFrom, devFrom+devEvery*float64(len(Fiction.Devices)))
	boot := kit.Span(c.P, bootAt, startAt+0.02)
	beep := c.P >= beepFrom && c.P < beepTo
	for r := 0; r < rows; r++ {
		for q := 0; q < cols; q++ {
			i := r*cols + q
			x, y := x0+q*pitch, y0+r*pitch
			rc := image.Rect(x, y, x+cell, y+cell)
			switch {
			case beep:
				kit.Fill(c.Fore, rc, pal.Hi)
			case r == rows-1:
				// The last row is the devices' lamps.
				if devs*float64(cols) > float64(q) {
					kit.Fill(c.Fore, rc, pal.Accent)
				} else if !c.Mono {
					kit.Fill(c.Back, rc, c.Mix(pal.BG, pal.Dim, 0.6))
				}
			case c.P >= bootAt && c.Rnd(uint32(i), 6) < boot:
				kit.Fill(c.Fore, rc, pal.Accent)
			case c.Rnd(uint32(i), 5) < mem:
				kit.Fill(c.Fore, rc, pal.Mid)
			case !c.Mono:
				kit.Fill(c.Back, rc, c.Mix(pal.BG, pal.Dim, 0.6))
			}
		}
	}
}
