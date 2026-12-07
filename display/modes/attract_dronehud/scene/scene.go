package scene

import (
	"fmt"
	"image"
	"math"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// DroneHUD is a drone's night-vision view: contour lines sliding past, a
// compass ribbon and altitude and speed ladders, tracked boxes drifting about,
// and a reticle that drags itself onto one of them and locks.
var Scene = kit.Scene{
	ID: "dronehud",
	Palette: kit.Palette{
		BG: kit.RGB(0x060A07), Dim: kit.RGB(0x1F3A22), Mid: kit.RGB(0x9ADB5A), Hi: kit.RGB(0xF0FFD8),
		Accent: kit.RGB(0xFFB000), Warn: kit.RGB(0xFF4A2A),
		Glow: kit.RGBA(0x80D040, 0x90), GhostL: kit.RGB(0xFF4A2A), GhostR: kit.RGB(0xFFD060),
	},
	Poster: 0.58,
	Draw:   drawDroneHUD,
}

func drawDroneHUD(c *kit.Canvas) {
	pal := c.Pal
	words := droneFor(c)
	th := max(1, c.U)

	// Ground contours rolling by beneath the camera.
	for k := 0; k < 7; k++ {
		base := float64(c.H) * (0.5 + 0.07*float64(k))
		amp := float64(c.H) * (0.015 + 0.01*float64(k))
		fq := 0.02 * (1 + 0.35*float64(k))
		for x := 0; x < c.W; x++ {
			y := base + amp*math.Sin(float64(x)*fq+c.T*(0.5+0.25*float64(k))+float64(k)*1.7)
			kit.Plot(c.Back, x, int(y), pal.Dim)
		}
	}

	// Tracked boxes. Box 0 is the one the reticle locks onto.
	lock := kit.Smooth(kit.Span(c.P, 0.2, 0.65))
	locked := c.P >= 0.65
	var targets [3]image.Point
	for i := range targets {
		cx := float64(c.W) * (0.28 + 0.44*c.Rnd(uint32(i), 81))
		cy := float64(c.H) * (0.42 + 0.16*c.Rnd(uint32(i), 82))
		cx += math.Sin(c.T*0.4+float64(i)*2) * float64(c.W) * 0.07
		cy += math.Cos(c.T*0.33+float64(i)*3) * float64(c.H) * 0.035
		targets[i] = image.Pt(int(cx), int(cy))
		bw, bh := max(4, c.W*(10+3*i)/100), max(4, c.H*(9+2*i)/100)
		col := pal.Mid
		if i == 0 {
			grow := 1 + 0.9*(1-lock)
			bw, bh = int(float64(bw)*grow), int(float64(bh)*grow)
			if locked {
				col = pal.Warn
			}
		}
		r := image.Rect(targets[i].X-bw/2, targets[i].Y-bh/2, targets[i].X+bw/2, targets[i].Y+bh/2)
		kit.Box(c.Fore, r, th, col)
		if !c.Small() {
			t := c.Type(5)
			kit.Text(c.Fore, t, fmt.Sprintf("%s%02d", words.tag, i+1), r.Min.X, r.Min.Y-t.H()-th, col)
		}
	}

	// The reticle, dragged toward box 0 as the lock closes.
	rc := image.Pt(
		int(float64(c.W/2)+float64(targets[0].X-c.W/2)*lock),
		int(float64(c.H/2)+float64(targets[0].Y-c.H/2)*lock),
	)
	rr := max(3, min(c.W, c.H)/10)
	rcol := pal.Accent
	if locked {
		rcol = pal.Warn
	}
	kit.Ring(c.Fore, rc.X, rc.Y, max(0, rr-th), rr, rcol)
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		kit.Line(c.Fore, rc.X+d[0]*rr, rc.Y+d[1]*rr, rc.X+d[0]*(rr*3/2), rc.Y+d[1]*(rr*3/2), th, rcol)
	}
	kit.Fill(c.Fore, image.Rect(rc.X-th, rc.Y-th, rc.X+th+1, rc.Y+th+1), rcol)

	if c.Small() {
		return
	}
	t := c.Type(6)
	drawCompass(c, t)
	drawLadder(c, t, c.W*7/100, 412, "ALT")
	drawLadder(c, t, c.W*93/100, 38, "SPD")

	foot := c.H - t.H() - c.H/40
	kit.Text(c.Fore, t, fmt.Sprintf("%s %d%%", words.battery, 87-int(c.P*9)), c.W*12/100, foot, pal.Mid)
	if kit.Blink(c.T, 1.0) {
		kit.Text(c.Fore, t, "REC", c.W*80/100-t.Width(3), foot, pal.Warn)
	}
	msg := fmt.Sprintf("%s %d", words.tracking, len(targets))
	col := pal.Accent
	if locked {
		msg, col = words.locked, pal.Warn
		if !kit.Blink(c.T, 0.5) {
			return
		}
	}
	kit.TextC(c.Fore, t, msg, c.W/2, foot, col)
}

// drawCompass draws the heading ribbon along the top: ticks sliding past a
// fixed caret, with a number at every tenth degree.
func drawCompass(c *kit.Canvas, t kit.Type) {
	span := c.W * 6 / 10
	x0 := (c.W - span) / 2
	y := c.H/22 + t.H() + 2
	pxPerDeg := float64(span) / 60
	heading := math.Mod(float64(c.Seed%360)+c.T*5, 360)
	kit.Fill(c.Fore, image.Rect(x0, y, x0+span, y+1), c.Pal.Mid)
	for d := -30; d <= 30; d++ {
		deg := int(math.Floor(heading)) + d
		x := x0 + span/2 + int((float64(deg)-heading)*pxPerDeg)
		if x < x0 || x > x0+span {
			continue
		}
		deg = ((deg % 360) + 360) % 360
		switch {
		case deg%10 == 0:
			kit.Fill(c.Fore, image.Rect(x, y-max(3, c.U*3), x+1, y), c.Pal.Mid)
			kit.TextC(c.Fore, t, fmt.Sprintf("%03d", deg), x, y-max(3, c.U*3)-t.H()-1, c.Pal.Mid)
		case deg%5 == 0:
			kit.Fill(c.Fore, image.Rect(x, y-max(2, c.U*2), x+1, y), c.Pal.Mid)
		}
	}
	kit.Line(c.Fore, c.W/2, y+2, c.W/2-3, y+2+4, 1, c.Pal.Accent)
	kit.Line(c.Fore, c.W/2, y+2, c.W/2+3, y+2+4, 1, c.Pal.Accent)
}

// drawLadder draws a vertical scale at x, sliding past a fixed marker, with a
// number at every major tick and the readout beside the marker.
func drawLadder(c *kit.Canvas, t kit.Type, x, value int, label string) {
	step := max(5, c.H/16)
	off := int(c.T*float64(step)*0.6) % (step * 4)
	tick := max(3, c.U*3)
	for y := -step * 4; y < c.H+step*4; y += step {
		yy := y + off
		if yy < c.H/6 || yy > c.H*5/6 {
			continue
		}
		major := ((y/step)%4+4)%4 == 0
		w := tick
		if major {
			w = tick * 2
		}
		kit.Fill(c.Fore, image.Rect(x, yy, x+w, yy+1), c.Pal.Mid)
	}
	kit.Fill(c.Fore, image.Rect(x-tick, c.H/2-1, x+tick*3, c.H/2+1), c.Pal.Accent)
	s := fmt.Sprintf("%s %d", label, value+int(c.T*3))
	kit.Text(c.Fore, t, s, max(1, min(x-tick, c.W-t.Width(len(s))-1)), c.H/2+t.H(), c.Pal.Accent)
}
