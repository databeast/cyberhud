package scene

import (
	"fmt"
	"image"
	"math"

	kit "github.com/databeast/cyberhud/display/attractkit"
)

// Scene is the seismograph scene: a paper strip scrolls past a pen, quiet at
// first, then a P-wave tremor, then the S-wave slams the trace against its
// limits and dies away while the magnitude settles.
var Scene = kit.Scene{
	ID: "seismograph",
	Palette: kit.Palette{
		BG: kit.RGB(0x0B0806), Dim: kit.RGB(0x3A2A12), Mid: kit.RGB(0xE8A33A), Hi: kit.RGB(0xFFE9B8),
		Accent: kit.RGB(0xFF7A1A), Warn: kit.RGB(0xFF3B2E),
		Glow: kit.RGBA(0xE8A33A, 0x90), GhostL: kit.RGB(0xFF3B2E), GhostR: kit.RGB(0xFFD060),
	},
	Poster: 0.46,
	Draw:   drawSeismograph,
}

// The quake's timeline, as fractions of the run: the P-wave arrives, then the
// S-wave, then both die away; the event is logged near the end.
const (
	pArrive = 0.28
	sArrive = 0.38
	logAt   = 0.64
	// peakMag is the magnitude the event settles on.
	peakMag = 6.4
	// visible is the seconds of paper in view.
	visible = 5.0
)

// quake is the event's contribution to one channel at second t of a run of
// total seconds: a fast low P-wave tremor, then the large slow S-wave.
// ch varies the channels' amplitude and phase.
func quake(t, total float64, ch int) float64 {
	q := t / total
	gain := 1 - 0.2*float64(ch)
	ph := 0.7 * float64(ch)
	v := 0.0
	if q >= pArrive {
		env := kit.Span(q, pArrive, pArrive+0.01) * math.Exp(-(q-pArrive)/0.12)
		v += 0.16 * env * math.Sin(2*math.Pi*9*(t+ph)) * (1 + 0.5*math.Sin(2*math.Pi*3.1*t))
	}
	if q >= sArrive {
		env := kit.Smooth(kit.Span(q, sArrive, sArrive+0.012)) * math.Exp(-(q-sArrive)/0.085)
		w := math.Sin(2*math.Pi*2.2*(t+ph)) + 0.5*math.Sin(2*math.Pi*3.7*t+1) + 0.25*math.Sin(2*math.Pi*6.1*t)
		v += 0.95 * env * w / 1.6
	}
	return v * gain
}

// trace is channel ch's pen position at second t, -1..1: the microseism
// always present, plus the quake.
func trace(c *kit.Canvas, t, total float64, ch int) float64 {
	f := float64(ch)
	base := 0.03*(math.Sin(2*math.Pi*0.9*t+f)+0.6*math.Sin(2*math.Pi*2.3*t+2*f)) +
		0.02*(2*c.Rnd(uint32(math.Floor(t*60))+1000, uint32(ch))-1)
	return math.Max(-1, math.Min(1, base+quake(t, total, ch)))
}

func drawSeismograph(c *kit.Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	total := float64(kit.DefaultDwell)
	if c.P > 0.001 {
		total = c.T / c.P
	}
	q := c.P
	hot := pal.Mid
	event := q >= sArrive && q < logAt
	if q >= sArrive {
		hot = pal.Warn
	}

	var top, bot int
	if c.Small() {
		top, bot = th*2, c.H-th*2
	} else {
		top, bot = c.H*22/100, c.H*84/100
	}
	n := 1
	if !c.Small() && bot-top >= 90 {
		n = 3
	}
	band := (bot - top) / n

	// The paper: a second per line, every fifth heavier; mono panels get
	// tick marks at the top of each band instead of a grid.
	minor := c.Mix(pal.BG, pal.Dim, 0.4)
	for k := int(math.Floor(c.T - visible)); k <= int(math.Ceil(c.T)); k++ {
		x := int(float64(c.W) * (1 - (c.T-float64(k))/visible))
		if x < 0 || x >= c.W {
			continue
		}
		major := k%5 == 0
		switch {
		case c.Mono:
			for b := 0; b < n; b++ {
				l := th * 2
				if major {
					l = th * 4
				}
				kit.Fill(c.Back, image.Rect(x, top+b*band, x+th, top+b*band+l), pal.Dim)
			}
		case major:
			kit.Fill(c.Back, image.Rect(x, top, x+th, bot), pal.Dim)
		default:
			kit.Fill(c.Back, image.Rect(x, top, x+1, bot), minor)
		}
	}
	for b := 0; b < n; b++ {
		mid := top + b*band + band/2
		if !c.Mono {
			kit.Fill(c.Back, image.Rect(0, mid, c.W, mid+1), minor)
			if n > 1 {
				kit.Fill(c.Back, image.Rect(0, top+b*band, c.W, top+b*band+1), pal.Dim)
			}
		}
	}

	// The traces, drawn out to the pen at the right edge.
	for b := 0; b < n; b++ {
		mid := top + b*band + band/2
		amp := float64(band) * 0.45
		prev := image.Pt(-1, 0)
		for x := 0; x < c.W; x++ {
			t := c.T - (1-float64(x)/float64(c.W))*visible
			p := image.Pt(x, mid-int(trace(c, t, total, b)*amp))
			if prev.X >= 0 {
				kit.Line(c.Fore, prev.X, prev.Y, p.X, p.Y, th, c.Mix(pal.Dim, hot, float64(x)/float64(c.W)))
			}
			prev = p
		}
		kit.Disc(c.Fore, prev.X-th, prev.Y, max(1, c.U*2), pal.Hi)
	}

	if c.Small() {
		return
	}

	t := c.Type(8)
	margin := max(th*2, c.W/25)
	pick := func(avail int, opts ...string) string {
		for _, o := range opts {
			if t.Width(len(o)) <= avail {
				return o
			}
		}
		return opts[len(opts)-1]
	}

	// Header: station name left, magnitude reading right.
	mag := "M --.-"
	if q >= pArrive {
		mag = fmt.Sprintf("M %.1f", peakMag*kit.Smooth(kit.Span(q, pArrive, sArrive+0.06)))
	}
	rw := t.Width(len(mag))
	hy := max(th*2, c.H/25)
	magCol := pal.Hi
	if q >= sArrive {
		magCol = pal.Warn
	}
	kit.Text(c.Fore, t, mag, c.W-margin-rw, hy, magCol)
	if title := pick(c.W-2*margin-rw-t.Adv(), "SEISMOGRAPH", "SEISMO", ""); title != "" {
		kit.Text(c.Fore, t, title, margin, hy, pal.Mid)
	}

	// Footer: what the instrument is reporting.
	var status string
	switch {
	case q < pArrive:
		status = pick(c.W-2*margin, "MONITORING", "MON")
	case q < sArrive:
		status = pick(c.W-2*margin, "P-WAVE DETECTED", "P-WAVE", "P")
	case q < logAt:
		status = pick(c.W-2*margin, "S-WAVE ARRIVAL", "S-WAVE", "S")
	default:
		status = pick(c.W-2*margin, "EVENT LOGGED", "LOGGED", "LOG")
	}
	fy := c.H - t.H() - c.H/40
	switch {
	case event:
		if kit.Blink(c.T, 0.6) {
			kit.Box(c.Fore, image.Rect(th, th, c.W-th, c.H-th), th*2, pal.Warn)
			kit.TextC(c.Fore, t, status, c.W/2, fy, pal.Warn)
		}
	case q >= sArrive:
		kit.TextC(c.Fore, t, status, c.W/2, fy, pal.Accent)
	default:
		kit.TextC(c.Fore, t, status, c.W/2, fy, pal.Mid)
	}
}
