package scene

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"

	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/display/widgets/waterfall"
)

// Scene is the dial-up scene: a modem call as a scrolling spectrogram, the
// dial tone and DTMF digits, the answer tone, the screech of the handshake
// widening to fill the band, and the quiet pair of carriers once connected, with
// a log of the handshake's stages beneath it that ends in CONNECTED.
var Scene = kit.Scene{
	ID: "dialup",
	Palette: kit.Palette{
		BG: kit.RGB(0x06040C), Dim: kit.RGB(0x2A1F4A), Mid: kit.RGB(0xA06BFF), Hi: kit.RGB(0xF4EAFF),
		Accent: kit.RGB(0x4DFF9A), Warn: kit.RGB(0xFF4D6A),
		Glow: kit.RGBA(0xA06BFF, 0x90), GhostL: kit.RGB(0xFF4D6A), GhostR: kit.RGB(0xD8C0FF),
	},
	Poster: 0.9,
	Draw:   drawDialup,
}

// The call's timeline, as fractions of the run.
const (
	dialToneFrom, dialToneTo = 0.06, 0.12
	digitsFrom               = 0.12
	digitEvery, digitLen     = 0.026, 0.016
	answerFrom, answerTo     = 0.40, 0.46
	screechFrom, screechTo   = 0.48, 0.80
	screechWide              = 0.74
	carrierFrom              = 0.80
	connectAt                = 0.86
	// window is how much of the run the spectrogram shows.
	window = 0.22
)

// number is what the modem dials.
const number = "5550199"

// stage is one step of the handshake log: when it starts, how long it runs,
// its label and what it reports when it finishes.
type stage struct {
	at, dur       float64
	label, result string
}

var stages = []stage{
	{0.04, 0.03, "ATZ", "OK"},
	{0.08, 0.22, "ATDT " + number, "OK"},
	{0.31, 0.08, "WAITING FOR ANSWER", "ANSWERED"},
	{0.40, 0.06, "ANSWER TONE 2100HZ", "OK"},
	{0.48, 0.05, "V.8 MENU", "OK"},
	{0.54, 0.05, "PHASE 1 NETWORK", "OK"},
	{0.60, 0.05, "PHASE 2 PROBING", "OK"},
	{0.66, 0.05, "PHASE 3 EQ TRAIN", "OK"},
	{0.72, 0.05, "PHASE 4 TRAINING", "OK"},
	{0.78, 0.05, "RATE NEGOTIATION", "33600"},
	{0.83, 0.03, "ERROR CONTROL LAPM", "OK"},
	{connectAt, 0, "CONNECT 33600", "V.42BIS"},
}

// dtmf maps a digit to its row and column tones, in hertz.
var dtmf = map[byte][2]float64{
	'1': {697, 1209}, '2': {697, 1336}, '3': {697, 1477},
	'4': {770, 1209}, '5': {770, 1336}, '6': {770, 1477},
	'7': {852, 1209}, '8': {852, 1336}, '9': {852, 1477},
	'0': {941, 1336},
}

// pos is where frequency f falls on the spectrogram's axis, 0 at the bottom.
func pos(f float64) float64 { return (f - 300) / 3100 }

func gauss(u, m, s float64) float64 { return math.Exp(-((u - m) * (u - m)) / (2 * s * s)) }

// level is the spectrogram's brightness at moment px of the run and frequency f
// (0..1), where k and iy key the call's noise to that column and row. Moments
// before the run began are dark.
func level(c *kit.Canvas, px, f, sigma float64, k uint32, iy int) float64 {
	if px < 0 {
		return 0
	}
	line := func(hz float64) float64 { return gauss(f, pos(hz), sigma) }
	n := c.Rnd(k, uint32(iy))
	v := 0.07 * n

	if px >= dialToneFrom && px < dialToneTo {
		v += 0.7 * (line(350) + line(440))
	}
	for i := 0; i < len(number); i++ {
		s := digitsFrom + float64(i)*digitEvery
		if px >= s && px < s+digitLen {
			t := dtmf[number[i]]
			v += line(t[0]) + line(t[1])
		}
	}
	if px >= answerFrom && px < answerTo {
		v += line(2100)
	}
	if px >= screechFrom && px < screechTo {
		w := 0.05 + 0.35*kit.Span(px, screechFrom, screechWide)
		v += 1.3 * n * gauss(f, 0.48, w)
		v += 0.9 * gauss(f, 0.5+0.4*math.Sin(px*70), sigma*1.5)
	}
	if px >= carrierFrom {
		v += 0.8 * kit.Span(px, carrierFrom, carrierFrom+0.04) * (line(1200) + line(2400))
	}
	return v
}

// peak is the brightest level the call reaches, which the waterfall's
// normalized values are scaled by.
const peak = 1.6

// call is the fake call as history: one moment per column of the waterfall that
// fits r, newest last, each with rows bins from lowest to highest frequency,
// every level normalized to 0..1.
func call(c *kit.Canvas, cols, rows int) [][]float64 {
	sigma := math.Max(0.012, 0.7/float64(rows))
	step := window / float64(cols)
	data := make([][]float64, cols)
	for ix := range data {
		px := c.P - (1-(float64(ix)+0.5)/float64(cols))*window
		k := uint32(0)
		if px >= 0 {
			k = uint32(px/step) + 1
		}
		moment := make([]float64, rows)
		for b := range moment {
			// Bin b is the b-th row up from the bottom.
			f := (float64(b) + 0.5) / float64(rows)
			moment[b] = math.Min(level(c, px, f, sigma, k, rows-1-b), peak) / peak
		}
		data[ix] = moment
	}
	return data
}

// spectrogram paints the call into r on the canvas's back layer, newest column
// at the right edge, in blocks s pixels square, through the waterfall widget.
func spectrogram(c *kit.Canvas, r image.Rectangle, s int) {
	pal := c.Pal
	cols, rows := waterfall.Size(r, s)
	if cols < 1 || rows < 1 {
		return
	}
	w, h := cols*s, rows*s
	x0, y0 := r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2
	cfg := waterfall.Config{
		Data:       call(c, cols, rows),
		Bounds:     image.Rect(x0, y0, x0+w, y0+h),
		Block:      s,
		Ramp:       []waterfall.Stop{{At: 0, Color: pal.BG}, {At: 1 / peak, Color: pal.Mid}, {At: 1, Color: pal.Hi}},
		Foreground: pal.Hi,
		Background: pal.BG,
	}
	if c.Mono {
		// A 1-bit panel has no ramp: a cell is on or off.
		cfg.Threshold = 0.5 / peak
	}
	sp := waterfall.Render(cfg)
	if sp == nil {
		return
	}
	draw.Draw(c.Back, sp.Image.Bounds().Add(sp.Place.Rect.Min), sp.Image, sp.Image.Bounds().Min, draw.Src)
}

// log is the handshake's rows at progress p and second t of the run: a stage
// printing dots while it runs and its result once it is done.
func log(c *kit.Canvas, p, t float64) []logRow {
	pal := c.Pal
	dots := strings.Repeat(".", 1+int(t*5)%3)
	var rows []logRow
	for _, s := range stages {
		switch {
		case p < s.at:
			return rows
		case p < s.at+s.dur:
			rows = append(rows, logRow{s.label, pal.Mid, dots, pal.Mid})
		default:
			rows = append(rows, logRow{s.label, pal.Mid, s.result, pal.Accent})
		}
	}
	return rows
}

// logRow is one line of the log: its label, and the result aligned to the
// right edge.
type logRow struct {
	text    string
	col     color.RGBA
	tail    string
	tailCol color.RGBA
}

func drawDialup(c *kit.Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	connected := c.P >= connectAt

	if c.Small() {
		spectrogram(c, image.Rect(th, th, c.W-th, c.H-th), 1)
		if connected && kit.Blink(c.T, 0.6) {
			kit.Box(c.Fore, image.Rect(0, 0, c.W, c.H), th, pal.Accent)
		}
		return
	}

	t := c.Type(6)
	margin := max(th*2, c.W/30)
	lineH := t.H() + th
	wfH := (c.H - 2*margin) * 40 / 100
	wf := image.Rect(margin, margin, c.W-margin, margin+wfH)
	spectrogram(c, wf, max(1, c.U))
	kit.Box(c.Back, wf, th, pal.Dim)

	// The log, newest line last, in the room below the spectrogram.
	logTop := wf.Max.Y + th*3
	fit := max(1, (c.H-margin-logTop)/lineH)
	rows := log(c, c.P, c.T)
	if len(rows) > fit {
		rows = rows[len(rows)-fit:]
	}
	for i, r := range rows {
		y := logTop + i*lineH
		kit.Text(c.Fore, t, r.text, margin, y, r.col)
		x := c.W - margin - t.Width(len(r.tail))
		x = max(x, margin+t.Width(len(r.text))+t.Adv())
		kit.Text(c.Fore, t, r.tail, x, y, r.tailCol)
	}

	if !connected {
		return
	}

	// CONNECTED, over the spectrogram, in the largest type that fits it.
	big := c.TypeForCols(len("CONNECTED"), wf.Dx()-th*8, wfH*45/100)
	word := "CONNECTED"
	if big.Width(len(word)) > wf.Dx()-th*8 {
		word = "OK"
	}
	bw, bh := big.Width(len(word)), big.H()
	cx, cy := wf.Min.X+wf.Dx()/2, wf.Min.Y+wf.Dy()/2
	box := image.Rect(cx-bw/2-th*3, cy-bh/2-th*3, cx+bw/2+th*3, cy+bh/2+th*3)
	if box.Dy() <= wf.Dy() && box.Dx() <= wf.Dx() {
		kit.Fill(c.Back, box, pal.BG)
		if kit.Blink(c.T, 0.8) {
			kit.Box(c.Fore, box, th, pal.Accent)
		}
		kit.TextC(c.Fore, big, word, cx, cy-bh/2, pal.Accent)
	}
	if rate := "33600 BPS"; wfH > box.Dy()+t.H()*2 && t.Width(len(rate)) <= wf.Dx() {
		kit.TextC(c.Fore, t, rate, cx, box.Max.Y+th*2, pal.Hi)
	}
}
