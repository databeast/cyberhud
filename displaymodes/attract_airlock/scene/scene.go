package scene

import (
	"fmt"
	"image"
	"image/color"
	"math"

	kit "github.com/databeast/cyberhud/display/attractkit"
)

// Scene is the airlock scene: the inner door seals, the pump drags the
// pressure from a full atmosphere to nothing while the lamp flashes, the lamp
// goes green at equal pressure, and the outer door slides open on the stars.
var Scene = kit.Scene{
	ID: "airlock",
	Palette: kit.Palette{
		BG: kit.RGB(0x05070A), Dim: kit.RGB(0x2A323C), Mid: kit.RGB(0xFFB000), Hi: kit.RGB(0xF2F6FF),
		Accent: kit.RGB(0x3CFF8A), Warn: kit.RGB(0xFF3B2E),
		Glow: kit.RGBA(0xFFB000, 0x80), GhostL: kit.RGB(0xFF3B2E), GhostR: kit.RGB(0xFFD060),
	},
	Poster: 0.84,
	Draw:   drawAirlock,
}

// The run's timeline, as fractions.
const (
	sealedAt = 0.06 // the inner door is sealed
	depFrom  = 0.12 // the pump starts
	depTo    = 0.62 // the pressure reaches nothing
	openFrom = 0.70 // the outer door starts to open
	openTo   = 0.80 // and is open
	// atm is the pressure the lock starts at, in kilopascals.
	atm = 101
	// o2 is the oxygen the lock starts at, in percent.
	o2 = 21
)

// stripes paints diagonal stripes of col over r of img.
func stripes(img *image.RGBA, r image.Rectangle, period int, col color.RGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if ((x+y)/period)%2 == 0 {
				kit.Plot(img, x, y, col)
			}
		}
	}
}

func drawAirlock(c *kit.Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	p := c.P
	text := !c.Small()

	// The lock's state at this moment.
	dep := kit.Smooth(kit.Span(p, depFrom, depTo))
	pressure := float64(atm) * (1 - dep)
	if dep > 0 && dep < 1 {
		pressure = math.Max(0, pressure+1.2*math.Sin(c.T*9))
	}
	open := kit.Smooth(kit.Span(p, openFrom, openTo))
	pumping := p >= depFrom && p < depTo
	lamp := pal.Mid
	switch {
	case pumping && kit.Blink(c.T, 0.6):
		lamp = pal.Warn
	case pumping:
		lamp = c.Mix(pal.BG, pal.Warn, 0.35)
	case p >= depTo:
		lamp = pal.Accent
	}
	barCol := c.Mix(pal.Mid, pal.Accent, kit.Span(p, depTo-0.05, depTo))

	// Where everything goes.
	var t kit.Type
	margin := max(th*2, c.W/25)
	var hy, fy, readY, barY, barH, top, doorBot int
	lampR := max(1, min(c.W, c.H)/12)
	if text {
		t = c.Type(7)
		lampR = max(2, t.H()/3)
		hy = th * 2
		fy = c.H - t.H() - c.H/40
		barH = max(th*3, c.H/28)
		barY = fy - th*3 - barH
		readY = barY - th*2 - t.H()
		top, doorBot = hy+t.H()+th*3, readY-th*3
	} else {
		barH = max(th*2, c.H/8)
		barY = c.H - th - barH
		top, doorBot = th*2+lampR*2, barY-th*2
	}
	dh := doorBot - top
	dw := min(c.W-2*margin, max(dh*7/10, 8))
	if !text {
		dw = c.W - th*4
	}

	// The pressure bar: segments lit in proportion to the pressure left.
	segs := max(4, min(24, c.W/(th*6)))
	lit := int(math.Ceil(pressure / atm * float64(segs)))
	bx0, bx1 := margin, c.W-margin
	if !text {
		bx0, bx1 = th, c.W-th
	}
	segW := (bx1 - bx0) / segs
	for i := 0; i < segs; i++ {
		r := image.Rect(bx0+i*segW, barY, bx0+(i+1)*segW-max(1, th), barY+barH)
		if i < lit {
			kit.Fill(c.Fore, r, barCol)
		} else if !c.Mono {
			kit.Fill(c.Back, r, pal.Dim)
		} else {
			kit.Box(c.Back, r, 1, pal.Dim)
		}
	}

	// The status lamp.
	lampX, lampY := margin+lampR, hy+lampR
	if text {
		lampY = hy + t.H()/2
	} else {
		lampX, lampY = c.W/2, th+lampR
	}
	kit.Disc(c.Fore, lampX, lampY, lampR, lamp)

	// The door: a frame, the stars beyond it, and two leaves sliding apart.
	if dh >= 4 && dw >= 4 {
		cx := c.W / 2
		frame := image.Rect(cx-dw/2, top, cx+dw/2, top+dh)
		fw := max(1, th*2)
		kit.Box(c.Back, frame, fw, pal.Dim)
		in := frame.Inset(fw)
		if gap := int(float64(in.Dx()) * open); gap > 0 {
			gx0 := cx - gap/2
			for k := 0; k < 28; k++ {
				sx := gx0 + int(c.Rnd(uint32(k), 1)*float64(gap))
				sy := in.Min.Y + int(c.Rnd(uint32(k), 2)*float64(in.Dy()))
				b := 0.5 + 0.5*math.Sin(c.T*3+float64(k))
				kit.Fill(c.Fore, image.Rect(sx, sy, sx+th, sy+th), c.Mix(pal.Dim, pal.Hi, 0.3+0.7*b))
			}
		}
		leaf := (in.Dx() - int(float64(in.Dx())*open) + 1) / 2
		leafCol := c.Mix(pal.Dim, pal.Mid, 0.25)
		for _, r := range []image.Rectangle{
			image.Rect(in.Min.X, in.Min.Y, in.Min.X+leaf, in.Max.Y),
			image.Rect(in.Max.X-leaf, in.Min.Y, in.Max.X, in.Max.Y),
		} {
			if r.Empty() {
				continue
			}
			if c.Mono {
				kit.Box(c.Back, r, 1, pal.Dim)
			} else {
				kit.Fill(c.Back, r, leafCol)
			}
		}
		// Hazard stripes down each leaf's meeting edge.
		if leaf > 0 {
			edge := min(leaf, max(th*3, dw/12))
			period := max(2, th*3)
			stripes(c.Back, image.Rect(in.Min.X+leaf-edge, in.Min.Y, in.Min.X+leaf, in.Max.Y), period, pal.Warn)
			stripes(c.Back, image.Rect(in.Max.X-leaf, in.Min.Y, in.Max.X-leaf+edge, in.Max.Y), period, pal.Warn)
		}
	}

	if !text {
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

	// Header and pressure readout.
	kit.TextC(c.Fore, t, pick(avail-lampR*4, "AIRLOCK 02", "AIRLOCK", "AL"), c.W/2, hy, pal.Hi)
	reading := fmt.Sprintf("%d KPA", int(math.Round(pressure)))
	label := pick(avail-t.Width(len(reading))-t.Adv(), "PRESSURE", "PRESS", "")
	kit.Text(c.Fore, t, label, margin, readY, pal.Mid)
	kit.Text(c.Fore, t, reading, c.W-margin-t.Width(len(reading)), readY, barCol)

	// Status.
	var status string
	statusCol := pal.Mid
	switch {
	case p < sealedAt:
		status = pick(avail, "INNER DOOR SEALING", "SEALING", "SEAL")
	case p < depFrom:
		status = pick(avail, "INNER DOOR SEALED", "SEALED", "SEAL")
	case pumping:
		status, statusCol = pick(avail, "DEPRESSURIZING", "DEPRESS", "PUMP"), pal.Warn
	case p < openFrom:
		status, statusCol = pick(avail, "PRESSURE EQUAL", "EQUAL", "EQ"), pal.Accent
	case p < openTo:
		status, statusCol = pick(avail, "OUTER DOOR OPENING", "OPENING", "OPEN"), pal.Accent
	default:
		status, statusCol = pick(avail, "OUTER DOOR OPEN", "DOOR OPEN", "OPEN"), pal.Accent
	}
	kit.TextC(c.Fore, t, status, c.W/2, fy, statusCol)

	// A wide panel has room beside the door for the lock's checks.
	checks := []struct {
		text string
		col  color.RGBA
	}{
		{"INNER DOOR CLOSING", pal.Mid},
		{"PUMP STANDBY", pal.Mid},
		{fmt.Sprintf("O2 %d%%", int(math.Round(o2*pressure/atm))), pal.Mid},
		{"OUTER LOCKED", pal.Mid},
	}
	if p >= sealedAt {
		checks[0].text, checks[0].col = "INNER DOOR SEALED", pal.Accent
	}
	switch {
	case pumping:
		checks[1].text, checks[1].col = "PUMP RUNNING", pal.Warn
	case p >= depTo:
		checks[1].text, checks[1].col = "PUMP OFF", pal.Accent
	}
	switch {
	case p >= openTo:
		checks[3].text, checks[3].col = "OUTER OPEN", pal.Accent
	case p >= openFrom:
		checks[3].text, checks[3].col = "OUTER OPENING", pal.Accent
	case p >= depTo:
		checks[3].text, checks[3].col = "OUTER UNLOCKED", pal.Accent
	}
	if c.W/2-dw/2-margin*2 >= t.Width(len("INNER DOOR CLOSING")) {
		rowH := t.H() + th*3
		y := top + max(0, (dh-len(checks)*rowH)/2)
		for _, ch := range checks {
			kit.Text(c.Fore, t, ch.text, margin, y, ch.col)
			y += rowH
		}
	}
}
