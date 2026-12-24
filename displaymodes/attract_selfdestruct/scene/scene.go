package scene

import (
	"fmt"
	"image"
	"image/color"
	"math"

	kit "github.com/databeast/cyberhud/display/attractkit"
)

// Scene is the self-destruct scene: the doors lock out behind hazard stripes,
// a countdown starts over a reactor whose rings pulse faster and redder as it
// falls, the timer goes red, and at 00:01 the abort is accepted: the rings
// settle green and the sequence is cancelled.
var Scene = kit.Scene{
	ID: "selfdestruct",
	Palette: kit.Palette{
		BG: kit.RGB(0x0A0604), Dim: kit.RGB(0x4A2A12), Mid: kit.RGB(0xFFB000), Hi: kit.RGB(0xFFF0C8),
		Accent: kit.RGB(0x3CFF8A), Warn: kit.RGB(0xFF2A1A),
		Glow: kit.RGBA(0xFF6A1A, 0x90), GhostL: kit.RGB(0xFF2A1A), GhostR: kit.RGB(0xFFD060),
	},
	Poster: 0.82,
	Draw:   drawDestruct,
}

// The run's timeline, as fractions.
const (
	lockAt  = 0.04 // the lockout engages
	armedAt = 0.08 // the timer appears
	cdFrom  = 0.12 // the countdown starts
	cdTo    = 0.80 // the countdown reaches its last second
	abortAt = 0.86 // the abort is accepted at 00:01
	// calmSpan is how long the reactor takes to settle after the abort.
	calmSpan = 0.06
	// count is the seconds the timer starts from.
	count = 30
	// redFrom and redTo are how many seconds have elapsed when the timer starts
	// going red and when it is fully red.
	redFrom, redTo = 12, 24
	// critical is the seconds left when the core overloads.
	critical = 10
	twoPi    = 2 * math.Pi
)

// hazard paints diagonal stripes over rows y0..y1 of img, shift pixels along.
func hazard(img *image.RGBA, y0, y1, period, shift int, col color.RGBA) {
	for y := y0; y < y1; y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			if ((x+y+shift)/period)%2 == 0 {
				kit.Plot(img, x, y, col)
			}
		}
	}
}

func drawDestruct(c *kit.Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	p := c.P
	text := !c.Small()

	u := kit.Span(p, cdFrom, cdTo)
	calm := kit.Span(p, abortAt, abortAt+calmSpan)
	aborted := p >= abortAt
	rem := count
	if p >= cdFrom {
		rem = max(1, int(math.Ceil(float64(count)*(1-u))))
	}
	// The urgency of the reactor and the color it and the timer wear.
	urge := u * (1 - calm)
	hot := c.Mix(c.Mix(pal.Mid, pal.Warn, u), pal.Accent, calm)
	timerCol := c.Mix(c.Mix(pal.Mid, pal.Warn, kit.Span(float64(count-rem), redFrom, redTo)), pal.Accent, calm)
	overload := !aborted && rem <= critical

	// Where everything goes.
	var t kit.Type
	margin := max(th*2, c.W/25)
	hb := max(th*2, c.H/22)
	top, bot := th, c.H-th
	var hy, fy, fy2 int
	if text {
		t = c.Type(7)
		lineH := t.H() + th*2
		hy = hb + th*2
		fy = c.H - hb - th*2 - t.H()
		fy2 = fy - lineH
		top, bot = hy+lineH, fy2-th*2
	}
	cx, cy := c.W/2, (top+bot)/2
	r := min(c.W/2-margin, (bot-top)/2)
	if !text {
		r = min(c.W, c.H)/2 - th
	}
	if r < 2 {
		return
	}

	// The lockout stripes.
	if text && p >= lockAt && !aborted {
		col := pal.Warn
		if !kit.Blink(c.T, 0.8) {
			col = c.Mix(pal.BG, pal.Warn, 0.5)
		}
		shift := int(c.T * float64(hb) * 2)
		hazard(c.Back, 0, hb, hb, shift, col)
		hazard(c.Back, c.H-hb, c.H, hb, -shift+c.W*4, col)
	}

	// The reactor: rings pulsing outwards, faster and hotter as the count falls.
	freq := 0.8 + 3.5*urge
	for i := 0; i < 4; i++ {
		b := 0.5 + 0.5*math.Sin(twoPi*(c.T*freq-float64(i)*0.18))
		if c.Mono && b < 0.4 {
			continue
		}
		rr := r * (i + 1) / 4
		kit.Ring(c.Fore, cx, cy, max(0, rr-max(1, th*2)), rr, c.Mix(pal.Dim, hot, b))
	}
	core := 0.5 + 0.5*math.Sin(twoPi*c.T*freq)
	kit.Disc(c.Fore, cx, cy, max(1, r/10), c.Mix(hot, pal.Hi, core))

	if !text {
		if overload && kit.Blink(c.T, 0.5) {
			kit.Box(c.Fore, image.Rect(0, 0, c.W, c.H), th, pal.Warn)
		}
		return
	}

	pick := func(avail int, opts ...string) string {
		for _, o := range opts {
			if t.Width(len(o)) <= avail {
				return o
			}
		}
		return opts[len(opts)-1]
	}
	avail := c.W - 2*margin
	if h := pick(avail, "SELF-DESTRUCT", "DESTRUCT", "BOOM"); h != "" {
		kit.TextC(c.Fore, t, h, c.W/2, hy, pal.Hi)
	}

	// The timer, on a plate over the reactor.
	clock := "--:--"
	switch {
	case p >= cdFrom:
		clock = fmt.Sprintf("%02d:%02d", rem/60, rem%60)
	case p >= armedAt:
		clock = fmt.Sprintf("%02d:%02d", count/60, count%60)
	}
	big := c.TypeForCols(len(clock), r*3/2, r*6/10)
	bw, bh := big.Width(len(clock)), big.H()
	plate := image.Rect(cx-bw/2-th*3, cy-bh/2-th*3, cx+bw/2+th*3, cy+bh/2+th*3)
	kit.Fill(c.Back, plate, pal.BG)
	frame := pal.Dim
	if overload && kit.Blink(c.T, 0.5) {
		frame = pal.Warn
	}
	kit.Box(c.Fore, plate, th, frame)
	kit.TextC(c.Fore, big, clock, cx, cy-bh/2, timerCol)

	// The status, and the core's temperature.
	var status string
	statusCol := pal.Mid
	switch {
	case p < lockAt:
		status = pick(avail, "STANDBY", "STBY")
	case p < cdFrom:
		status = pick(avail, "LOCKOUT ENGAGED", "LOCKOUT", "LOCK")
	case overload:
		status, statusCol = pick(avail, "CORE OVERLOAD", "OVERLOAD", "!!"), pal.Warn
	case !aborted:
		status = pick(avail, "SELF-DESTRUCT ARMED", "ARMED", "ARM")
	case p < abortAt+calmSpan:
		status, statusCol = pick(avail, "ABORT ACCEPTED", "ABORT OK", "ABORT"), pal.Accent
	default:
		status, statusCol = pick(avail, "SEQUENCE CANCELLED", "CANCELLED", "OK"), pal.Accent
	}
	if !overload || kit.Blink(c.T, 0.5) {
		kit.TextC(c.Fore, t, status, c.W/2, fy, statusCol)
	}
	temp := fmt.Sprintf("CORE %04dK", 2800+int(4200*urge))
	if t.Width(len(temp)) > avail {
		temp = fmt.Sprintf("%04dK", 2800+int(4200*urge))
	}
	kit.TextC(c.Fore, t, temp, c.W/2, fy2, hot)
}
