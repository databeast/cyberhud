package scene

import (
	"image"
	"image/color"
	"math"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// NeonStreet is a rain-slicked street at night: neon signs buzzing and
// stuttering over dark shopfronts, their light smeared across the wet road,
// rain falling, ripples spreading, a lone figure under an umbrella.
var Scene = kit.Scene{
	ID: "neonstreet",
	Palette: kit.Palette{
		BG: kit.RGB(0x070510), Dim: kit.RGB(0x2A1A44), Mid: kit.RGB(0xFF4DA6), Hi: kit.RGB(0xFFF0E8),
		Accent: kit.RGB(0xFFB347), Warn: kit.RGB(0x8C7CFF),
		Glow: kit.RGBA(0xFF3C9E, 0xB0), GhostL: kit.RGB(0xFF2A3A), GhostR: kit.RGB(0x7A5CFF),
	},
	Poster: 0.4,
	Draw:   drawNeonStreet,
}

var signNames = []string{"RAMEN", "HOTEL", "BAR 24", "NOODLE", "CYBER", "DOCTOR", "NEO-MART", "PAWN", "CLINIC", "ARCADE"}

func drawNeonStreet(c *kit.Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	ground := c.H * 76 / 100

	// Shopfronts, then the wet road.
	for x, i := 0, 0; x < c.W; i++ {
		w := c.W * (14 + c.Pick(10, uint32(i), 111)) / 100
		top := c.H * (6 + c.Pick(28, uint32(i), 112)) / 100
		kit.Fill(c.Back, image.Rect(x, top, x+w-th, ground), c.Mix(pal.BG, pal.Dim, 0.25+0.3*c.Rnd(uint32(i), 113)))
		x += w
	}
	kit.Fill(c.Back, image.Rect(0, ground, c.W, c.H), c.Mix(pal.BG, pal.Dim, 0.14))
	kit.Fill(c.Back, image.Rect(0, ground, c.W, ground+th), pal.Dim)

	signCols := []color.RGBA{pal.Mid, pal.Accent, pal.Warn}
	for i := 0; i < 4; i++ {
		col := signCols[i%len(signCols)]
		sw, sh := c.W*21/100, max(4, c.H*10/100)
		x := c.W*(4+24*i)/100 + c.Pick(max(1, c.W/20), uint32(i), 121)
		y := c.H * (14 + int(34*c.Rnd(uint32(i), 122))) / 100
		on := neonOpacity(c, i)
		lit := c.Mix(pal.BG, col, on)

		kit.Box(c.Fore, image.Rect(x, y, x+sw, y+sh), th*2, lit)
		if !c.Small() {
			name := signNames[(i*3+c.Pick(len(signNames), 123, 124))%len(signNames)]
			t := kit.TypeForCols(len(name), sw-th*6, max(8, sh-th*6))
			kit.TextC(c.Fore, t, name, x+sw/2, y+(sh-t.H())/2, lit)
		}
		// A support bracket and the spill of light on the wall beneath.
		kit.Fill(c.Back, image.Rect(x+sw/2-th, y+sh, x+sw/2+th, y+sh+max(2, c.H/30)), pal.Dim)

		// Reflection in the wet road: the sign mirrored about the kerb and
		// rippled, fading with distance.
		if c.Mono {
			continue
		}
		for yy := ground + th*2; yy < c.H; yy++ {
			depth := float64(yy-ground) / float64(c.H-ground)
			mirror := 2*ground - yy
			if mirror < y || mirror > y+sh {
				continue
			}
			dx := int(math.Sin(float64(yy)*0.4+c.T*2.5+float64(i)) * float64(c.U) * 1.6)
			kit.Fill(c.Back, image.Rect(x+dx, yy, x+sw+dx, yy+1), c.Tint(col, 0.22*on*(1-depth)))
		}
	}

	drawRain(c, ground)
	drawFigure(c, ground)
}

// neonOpacity is how bright sign i is: steady, with a stutter every few
// seconds, each sign on its own beat.
func neonOpacity(c *kit.Canvas, i int) float64 {
	period := 3.5 + 1.7*float64(i)
	t := math.Mod(c.T+c.Rnd(uint32(i), 131)*period, period)
	const stutter = 0.7
	if t >= stutter {
		return 1
	}
	return texteffect.Flicker(texteffect.Progress(t/stutter), c.Seed+uint32(i)).Opacity()
}

// drawRain falls diagonal streaks over the scene and spreads ripples on the road.
func drawRain(c *kit.Canvas, ground int) {
	n := 40 + c.W*c.H/500
	if c.Tiny() {
		n = c.W * c.H / 8
	}
	length := max(2, c.U*4)
	for i := 0; i < n; i++ {
		speed := 1.1 + 0.8*c.Rnd(uint32(i), 141)
		y := math.Mod(c.Rnd(uint32(i), 142)*float64(c.H)+c.T*float64(c.H)*speed, float64(c.H+length)) - float64(length)
		x := c.Rnd(uint32(i), 143)*float64(c.W) + y*0.12
		x = math.Mod(x+float64(c.W), float64(c.W))
		kit.Line(c.Back, int(x), int(y), int(x)+max(1, length/5), int(y)+length, 1, c.Tint(c.Pal.Hi, 0.3))
	}
	if c.Small() {
		return
	}
	for i := 0; i < 6; i++ {
		f := math.Mod(c.T*0.7+c.Rnd(uint32(i), 151), 1)
		cx := int(c.Rnd(uint32(i), 152) * float64(c.W))
		cy := ground + int(float64(c.H-ground)*(0.15+0.75*c.Rnd(uint32(i), 153)))
		rx := f * float64(c.W) * 0.05
		ry := rx * 0.3
		for a := 0.0; a < 2*math.Pi; a += 0.15 {
			kit.Plot(c.Back, cx+int(math.Cos(a)*rx), cy+int(math.Sin(a)*ry), c.Tint(c.Pal.Hi, 0.4*(1-f)))
		}
	}
}

// drawFigure walks a silhouette with an umbrella along the kerb.
func drawFigure(c *kit.Canvas, ground int) {
	if c.Tiny() {
		return
	}
	u := max(1, c.U)
	x := int(math.Mod(c.T*float64(c.W)*0.05+c.Rnd(161, 1)*float64(c.W), float64(c.W+40*u))) - 20*u
	y := ground + (c.H-ground)*40/100
	sil := c.Mix(c.Pal.BG, kit.Black, 0.8)
	kit.Fill(c.Back, image.Rect(x-u*2, y-u*9, x+u*2, y), sil)
	kit.Disc(c.Back, x, y-u*11, u*2, sil)
	kit.Arc(c.Back, x, y-u*13, 0, u*7, math.Pi, 2*math.Pi, sil)
	kit.Fill(c.Back, image.Rect(x, y-u*13, x+1, y-u*10), sil)
}
