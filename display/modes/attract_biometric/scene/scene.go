package scene

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/widgets/greeble"
)

// Biometric is a retinal scan: a beam sweeps an iris, the first read comes
// back NO MATCH, the second succeeds.
var Scene = kit.Scene{
	ID: "biometric",
	Palette: kit.Palette{
		BG: kit.RGB(0x0A0804), Dim: kit.RGB(0x4A3810), Mid: kit.RGB(0xE0A82E), Hi: kit.RGB(0xFFF0C0),
		Accent: kit.RGB(0x58F09A), Warn: kit.RGB(0xFF3B4E),
		Glow: kit.RGBA(0xFFB020, 0x98), GhostL: kit.RGB(0xFF3B4E), GhostR: kit.RGB(0xFFE080),
	},
	Poster: 0.62,
	Draw:   drawBiometric,
}

// Phases of the run: the first scan, its failure, the second scan, success.
const (
	bioScan1Start, bioScan1End = 0.08, 0.38
	bioFailEnd                 = 0.48
	bioScan2End                = 0.8
)

func drawBiometric(c *kit.Canvas) {
	pal := c.Pal
	words := bioFor(c)
	th := max(1, c.U)
	cx, cy := c.W/2, c.H*46/100
	r := max(4, min(c.W*30/100, c.H*29/100))

	failed := c.P >= bioScan1End && c.P < bioFailEnd
	ok := c.P >= bioScan2End
	scanning := !failed && !ok && c.P >= bioScan1Start
	s := 0.0
	switch {
	case c.P < bioFailEnd:
		s = kit.Span(c.P, bioScan1Start, bioScan1End)
	default:
		s = kit.Span(c.P, bioFailEnd, bioScan2End)
	}
	state := pal.Mid
	switch {
	case failed:
		state = pal.Warn
	case ok:
		state = pal.Accent
	}

	// The iris: fibres radiating from the pupil, the rim, and the pupil.
	pupil := int(float64(r) * (0.3 + 0.07*math.Sin(c.T*1.3)))
	rot := c.T * 0.06
	fibres := max(24, min(96, r*2))
	for i := 0; i < fibres; i++ {
		a := rot + float64(i)*2*math.Pi/float64(fibres)
		r1 := float64(r) * (0.72 + 0.26*c.Rnd(uint32(i), 101))
		col := c.Mix(pal.Dim, state, 0.25+0.6*c.Rnd(uint32(i), 102))
		kit.Line(c.Back, cx+int(math.Cos(a)*float64(pupil)), cy+int(math.Sin(a)*float64(pupil)),
			cx+int(math.Cos(a)*r1), cy+int(math.Sin(a)*r1), 1, col)
	}
	kit.Ring(c.Fore, cx, cy, max(0, r-th), r, state)
	kit.Disc(c.Back, cx, cy, pupil, pal.BG)
	kit.Ring(c.Fore, cx, cy, max(0, pupil-th), pupil, pal.Dim)
	kit.Disc(c.Fore, cx-r*3/10, cy-r*3/10, max(1, r/12), pal.Hi)

	// The read-out ring: ticks light up as the scan completes.
	ticks := 72
	lit := int(math.Round(s * float64(ticks)))
	for i := 0; i < ticks; i++ {
		a := float64(i)*2*math.Pi/float64(ticks) - math.Pi/2
		in, out := float64(r)*1.2, float64(r)*1.3
		if i%6 == 0 {
			out = float64(r) * 1.36
		}
		dst, col := c.Back, pal.Dim
		if i < lit || ok {
			dst, col = c.Fore, state
		}
		kit.Line(dst, cx+int(math.Cos(a)*in), cy+int(math.Sin(a)*in), cx+int(math.Cos(a)*out), cy+int(math.Sin(a)*out), th, col)
	}

	// The beam sweeping down and back over the eye.
	if scanning {
		sweep := math.Abs(math.Mod(c.T*0.9, 2) - 1) // 0..1..0
		y := cy - r*13/10 + int(sweep*float64(r)*26/10)
		kit.Fill(c.Fore, image.Rect(cx-r*14/10, y-th, cx+r*14/10, y+th+1), pal.Hi)
		if !c.Mono {
			kit.Fill(c.Fore, image.Rect(cx-r*14/10, y-r/3, cx+r*14/10, y), c.Tint(pal.Mid, 0.12))
		}
	}

	frameBrackets(c, image.Rect(cx-r*17/10, cy-r*17/10, cx+r*17/10, cy+r*17/10), state)

	if c.Small() {
		return
	}
	t := c.Type(7)
	kit.TextC(c.Fore, t, words.title, cx, c.H/30+1, pal.Mid)
	drawBioData(c, t, state)
	var msg string
	col := state
	switch {
	case ok:
		msg = words.ok
	case failed:
		msg = words.fail
		if !kit.Blink(c.T, 0.3) {
			msg = ""
		}
	case scanning:
		msg = fmt.Sprintf("%s %3d%%", words.scanning, int(s*100))
	default:
		msg = words.align
	}
	y := cy + r*17/10 + t.H()/2
	kit.TextC(c.Fore, t, msg, cx, y, col)
	if ok {
		kit.TextC(c.Fore, t, words.subject, cx, y+t.H()+th*2, pal.Hi)
	}
}

// drawBioData draws the readings down the two sides: a bar per channel on the
// left, hex words on the right, both churning.
func drawBioData(c *kit.Canvas, t kit.Type, state color.RGBA) {
	if c.W < 100 {
		return
	}
	rows := 8
	rowH := t.H() + max(2, c.U*2)
	y0 := (c.H - rows*rowH) / 2
	bw := c.W * 14 / 100
	for i := 0; i < rows; i++ {
		v := 0.25 + 0.75*c.Rnd(uint32(i), uint32(c.T*3)+uint32(i)*7)
		y := y0 + i*rowH
		kit.Fill(c.Back, image.Rect(c.W/30, y, c.W/30+bw, y+t.H()/2), c.Pal.Dim)
		kit.Fill(c.Fore, image.Rect(c.W/30, y, c.W/30+int(float64(bw)*v), y+t.H()/2), state)
		word := kit.Hex(uint32(c.Rnd(uint32(i), uint32(c.T*2)+99)*65535), 4)
		kit.Text(c.Fore, t, word, c.W-c.W/30-t.Width(4), y, c.Pal.Mid)
	}
}

// frameBrackets draws corner brackets around r from the shared greeble widget.
func frameBrackets(c *kit.Canvas, r image.Rectangle, col color.RGBA) {
	sp := greeble.Brackets(greeble.BracketsConfig{
		Bounds:    image.Rect(0, 0, r.Dx(), r.Dy()),
		Thickness: max(1, c.U),
		Color:     col,
		Breathe:   2 * 1e9,
	}, c.At)
	if sp == nil {
		return
	}
	draw.Draw(c.Fore, image.Rectangle{Min: r.Min, Max: r.Min.Add(sp.Image.Bounds().Size())}, sp.Image, image.Point{}, draw.Over)
}
