package scene

import (
	"image"
	"image/color"
	"image/draw"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/widgets/greeble"
)

// Popups is the movie hack at its silliest: alarm windows pile up over one
// another faster than anyone could read them, until the whole mess resolves
// into a giant ACCESS GRANTED.
var Scene = kit.Scene{
	ID: "popups",
	Palette: kit.Palette{
		BG: kit.RGB(0x0B0714), Dim: kit.RGB(0x3A2A5C), Mid: kit.RGB(0xA878F0), Hi: kit.RGB(0xF2E8FF),
		Accent: kit.RGB(0xFFC247), Warn: kit.RGB(0xFF4863),
		Glow: kit.RGBA(0xB05CFF, 0x98), GhostL: kit.RGB(0xFF4863), GhostR: kit.RGB(0xFFC247),
	},
	Poster: 0.6,
	Draw:   drawPopups,
}

type popup struct{ title, body string }

var popupList = []popup{
	{"WARNING", "FIREWALL BREACHED"},
	{"ALERT", "INTRUDER DETECTED"},
	{"TRACE", "3 HOPS REMAINING"},
	{"UPLOAD", "DOWNLOADING 99%"},
	{"SYSTEM", "ROOT ACCESS: ON"},
	{"ERROR", "0xDEADBEEF"},
	{"CAUTION", "ICE DETECTED"},
	{"SECURITY", "LOCKDOWN INITIATED"},
	{"CRITICAL", "MAINFRAME EXPOSED"},
}

// popupsEnd is how far through the run the windows stop and the banner takes over.
const popupsEnd = 0.84

func drawPopups(c *kit.Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	drawFaintGrid(c)

	ww, wh := c.W*52/100, c.H*24/100
	if c.Small() {
		ww, wh = c.W*60/100, c.H*30/100
	}
	shown := 0
	for i := range popupList {
		if c.P >= 0.05+float64(i)*0.08 {
			shown = i + 1
		}
	}
	if c.P >= popupsEnd {
		drawBanner(c)
		return
	}
	heads := []color.RGBA{pal.Warn, pal.Accent, pal.Mid}
	for i := 0; i < shown; i++ {
		x := c.Pick(max(1, c.W-ww), uint32(i), 11)
		y := c.Pick(max(1, c.H-wh), uint32(i), 12)
		r := image.Rect(x, y, x+ww, y+wh)
		hc := heads[i%len(heads)]
		kit.Clear(c.Fore, r)
		kit.Fill(c.Back, r, pal.BG)
		kit.Box(c.Fore, r, th, hc)
		if c.Small() {
			kit.Fill(c.Fore, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+max(1, wh/4)), hc)
			continue
		}
		t := kit.TypeAtMost(max(8, wh/5))
		bar := t.H() + max(2, c.U*2)
		kit.Fill(c.Fore, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+bar), hc)
		kit.Text(c.Fore, t, popupList[i].title, r.Min.X+c.U*2, r.Min.Y+(bar-t.H())/2, pal.BG)
		kit.Text(c.Fore, t, "X", r.Max.X-t.Width(1)-c.U*2, r.Min.Y+(bar-t.H())/2, pal.BG)
		body := popupList[i].body
		if i == 3 {
			// The classic: a bar that sticks at 99%.
			barY := r.Min.Y + bar + max(3, wh/6)
			bx0, bx1 := r.Min.X+c.U*2, r.Max.X-c.U*2
			kit.Fill(c.Back, image.Rect(bx0, barY, bx1, barY+max(3, c.U*3)), pal.Dim)
			kit.Fill(c.Fore, image.Rect(bx0, barY, bx0+(bx1-bx0)*99/100, barY+max(3, c.U*3)), hc)
		}
		kit.Text(c.Fore, t, body, r.Min.X+c.U*2, r.Min.Y+bar+max(2, wh/10), pal.Hi)
		if i == shown-1 && kit.Blink(c.T, 0.3) {
			kit.Text(c.Fore, t, "!!", r.Max.X-t.Width(2)-c.U*2, r.Max.Y-t.H()-c.U*2, hc)
		}
	}
}

// drawFaintGrid is the dim ruled backdrop behind the pile.
func drawFaintGrid(c *kit.Canvas) {
	if c.Mono || c.Small() {
		return
	}
	step := max(6, c.U*10)
	line := c.Mix(c.Pal.BG, c.Pal.Dim, 0.35)
	for x := 0; x < c.W; x += step {
		kit.Fill(c.Back, image.Rect(x, 0, x+1, c.H), line)
	}
	for y := 0; y < c.H; y += step {
		kit.Fill(c.Back, image.Rect(0, y, c.W, y+1), line)
	}
}

// drawBanner is the giant ACCESS GRANTED the pile resolves into.
func drawBanner(c *kit.Canvas) {
	pal := c.Pal
	in := kit.Span(c.P, popupsEnd, popupsEnd+0.04)
	flash := 1 - kit.Span(c.P, popupsEnd, popupsEnd+0.06)
	if flash > 0 && !c.Mono {
		kit.Fill(c.Fore, c.Fore.Rect, c.Tint(pal.Hi, 0.5*flash))
	}
	if sp := greeble.Brackets(greeble.BracketsConfig{
		Bounds: image.Rect(0, 0, c.W, c.H), Inset: c.U * 2, Thickness: max(1, c.U),
		Color: pal.Accent, Breathe: 2 * 1e9,
	}, c.At); sp != nil {
		draw.Draw(c.Fore, c.Fore.Rect, sp.Image, image.Point{}, draw.Over)
	}
	if c.Small() {
		kit.Fill(c.Fore, image.Rect(c.W/4, c.H/3, c.W/4+int(float64(c.W/2)*in), c.H*2/3), pal.Accent)
		return
	}
	big := kit.TypeForCols(7, c.W*86/100, max(8, c.H*30/100))
	small := kit.TypeForCols(27, c.W*86/100, max(8, c.H*9/100))
	y := (c.H - big.H()*2 - small.H()) / 2
	if in > 0.3 {
		kit.TextC(c.Fore, big, "ACCESS", c.W/2, y, pal.Accent)
		kit.TextC(c.Fore, big, "GRANTED", c.W/2, y+big.H(), pal.Accent)
	}
	if in >= 1 {
		kit.TextC(c.Fore, small, "WELCOME BACK, ADMINISTRATOR", c.W/2, y+big.H()*2+small.H()/2, pal.Hi)
	}
}
