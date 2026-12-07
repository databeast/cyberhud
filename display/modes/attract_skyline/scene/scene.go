package scene

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/widgets/backdrop"
)

// Skyline is a neon city against a synthwave horizon: two layers of towers
// sliding past, lit windows, a searchlight sweeping the sky, and a link
// resolving out of noise overhead.
var Scene = kit.Scene{
	ID: "skyline",
	Palette: kit.Palette{
		BG: kit.RGB(0x0B0618), Dim: kit.RGB(0x3A1248), Mid: kit.RGB(0xB04CC8), Hi: kit.RGB(0xFFF0DC),
		Accent: kit.RGB(0xFF2D95), Warn: kit.RGB(0xFFB547),
		Glow: kit.RGBA(0xFF2E88, 0xB0), GhostL: kit.RGB(0xFF2A3A), GhostR: kit.RGB(0x8C3CFF),
	},
	Poster: 0.62,
	Draw:   drawSkyline,
}

const horizonAt = 0.62

func drawSkyline(c *kit.Canvas) {
	pal := c.Pal
	hy := int(float64(c.H) * horizonAt)
	drawSky(c, hy)

	if sp := backdrop.Horizon(backdrop.HorizonConfig{
		Bounds:    image.Rect(0, 0, c.W, c.H),
		Horizon:   horizonAt,
		Grid:      kit.RGBA(0xFF2D95, 0xB0),
		SunTop:    kit.RGBA(0xFFD27A, 0xE0),
		SunBottom: kit.RGBA(0xFF2D95, 0xE0),
		SunSize:   0.26,
		Lines:     8,
		Speed:     3,
		Dissolve:  c.Mono,
	}, c.At); sp != nil {
		draw.Draw(c.Back, c.Back.Rect, sp.Image, image.Point{}, draw.Over)
	}

	if !c.Mono && !c.Tiny() {
		drawSearchlight(c, hy)
	}
	// Two layers of towers, the near one sliding faster.
	drawTowers(c, hy, c.W/9, 14, 38, 0.012, c.Mix(pal.BG, pal.Dim, 0.55), false)
	drawTowers(c, hy, c.W/6, 22, 52, 0.03, c.Mix(pal.BG, kit.Black, 0.7), true)

	if c.Small() {
		return
	}
	words := skyFor(c)
	t := kit.TypeForCols(len(words.headline), c.W*90/100, max(8, c.H*9/100))
	msg := texteffect.Decrypt(words.headline, texteffect.Progress(kit.Span(c.P, 0.1, 0.5)), c.Seed)
	kit.TextC(c.Fore, t, msg, c.W/2, c.H*8/100, pal.Hi)
	pct := int(math.Round(100 * kit.Span(c.P, 0.1, 0.9)))
	sub := kit.TypeAtMost(max(8, c.H*6/100))
	kit.TextC(c.Fore, sub, fmt.Sprintf("%s %3d%%  //  %s %dms", words.up, pct, words.lag, 4+c.Pick(9, 71, 72)), c.W/2, c.H*8/100+t.H()+c.U*2, pal.Warn)
}

// drawSky grades the sky from deep violet at the top to the horizon's glow,
// and scatters stars.
func drawSky(c *kit.Canvas, hy int) {
	if c.Mono {
		for i := 0; i < c.W*hy/160; i++ {
			kit.Plot(c.Back, c.Pick(c.W, uint32(i), 81), c.Pick(max(1, hy), uint32(i), 82), c.Pal.Hi)
		}
		return
	}
	for y := 0; y < hy; y++ {
		kit.Fill(c.Back, image.Rect(0, y, c.W, y+1), c.Mix(c.Pal.BG, c.Pal.Dim, math.Pow(float64(y)/float64(max(1, hy)), 2)))
	}
	for i := 0; i < c.W*hy/700; i++ {
		x, y := c.Pick(c.W, uint32(i), 81), c.Pick(max(1, hy*3/4), uint32(i), 82)
		tw := 0.4 + 0.6*math.Abs(math.Sin(c.T*(0.6+c.Rnd(uint32(i), 83))+float64(i)))
		kit.Plot(c.Back, x, y, c.Tint(c.Pal.Hi, tw*0.8))
	}
}

// drawSearchlight sweeps a soft beam across the sky from a tower's foot.
func drawSearchlight(c *kit.Canvas, hy int) {
	sx := c.W * 3 / 10
	ang := 0.5 * math.Sin(c.T*0.45+float64(c.Seed%7))
	for y := 0; y < hy; y++ {
		rise := float64(hy - y)
		cx := sx + int(math.Tan(ang)*rise)
		half := int(rise*0.07) + c.U
		kit.Fill(c.Back, image.Rect(cx-half, y, cx+half, y+1), c.Tint(c.Pal.Hi, 0.07))
	}
}

// drawTowers draws a row of towers standing on the horizon, sliding left at
// speed (as a fraction of the width per second). The near row is lit.
func drawTowers(c *kit.Canvas, hy, bw, minPct, maxPct int, speed float64, body color.RGBA, near bool) {
	bw = max(3, bw)
	shift := c.T * speed * float64(c.W)
	first := int(math.Floor(shift / float64(bw)))
	layer := uint32(bw)
	for i := first - 1; i*bw-int(shift) < c.W; i++ {
		k := uint32(i + 1000)
		h := (minPct + c.Pick(maxPct-minPct+1, k, layer)) * c.H / 100
		w := bw - max(1, c.U)
		x := i*bw - int(shift)
		r := image.Rect(x, hy-h, x+w, hy)
		kit.Fill(c.Back, r, body)
		if !near || c.Tiny() {
			continue
		}
		// Lit windows, flickering now and then.
		wx, wy := max(2, c.U*4), max(3, c.U*5)
		for yy := r.Min.Y + wy; yy+wy < r.Max.Y; yy += wy * 2 {
			for xx := r.Min.X + wx/2; xx+wx < r.Max.X; xx += wx * 2 {
				id := uint32(xx*31+yy*17) + k
				if c.Pick(100, id, 91) > 38 {
					continue
				}
				on := c.Pick(40, id, uint32(c.T*2)) != 0
				if !on {
					continue
				}
				col := c.Pal.Warn
				if c.Pick(3, id, 92) == 0 {
					col = c.Pal.Accent
				}
				kit.Fill(c.Fore, image.Rect(xx, yy, xx+max(1, wx/2), yy+max(1, wy/2)), col)
			}
		}
		// A neon sign on the odd tower.
		if c.Pick(4, k, 93) == 0 && !c.Small() {
			sr := image.Rect(r.Min.X+w/5, r.Min.Y+h/10, r.Max.X-w/5, r.Min.Y+h/10+max(4, h/10))
			if kit.Blink(c.T+c.Rnd(k, 94)*3, 1.4) || c.Pick(5, k, 95) != 0 {
				kit.Box(c.Fore, sr, max(1, c.U), c.Pal.Accent)
			}
		}
	}
}
