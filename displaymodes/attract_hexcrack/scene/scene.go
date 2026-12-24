package scene

import (
	"fmt"
	"image"

	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/displaymodes/attract_hexcrack/source"
)

// Scene is the hexcrack scene, a wall of churning hex with a password being brute-forced in a
// window over it, ending in the flash of ACCESS GRANTED.
var Scene = kit.Scene{
	ID: "hexcrack",
	Palette: kit.Palette{
		BG: kit.RGB(0x050810), Dim: kit.RGB(0x1D3358), Mid: kit.RGB(0x5B86E8), Hi: kit.RGB(0xDCE8FF),
		Accent: kit.RGB(0x45F08F), Warn: kit.RGB(0xFF3355),
		Glow: kit.RGBA(0x3C64FF, 0xA0), GhostL: kit.RGB(0xFF3355), GhostR: kit.RGB(0x45F08F),
	},
	Poster: 0.5,
	Draw:   func(c *kit.Canvas) { drawHexCrack(c, "") },
}

// With is the scene with the policy's knobs bound into its Draw.
func With(k source.Policy) kit.Scene {
	s := Scene
	s.Draw = func(c *kit.Canvas) { drawHexCrack(c, k.Password) }
	return s
}

// grantedAt is how far through the run the password falls.
const grantedAt = 0.76

// drawHexCrack draws the scene. password is the string to crack; empty keeps
// the one the run's wording came with.
func drawHexCrack(c *kit.Canvas, password string) {
	pal := c.Pal
	words := crackFor(c)
	if password != "" {
		words.password = password
	}
	granted := c.P >= grantedAt
	drawHexWall(c)

	// The cracking window.
	bw, bh := c.W*76/100, c.H*46/100
	box := image.Rect((c.W-bw)/2, (c.H-bh)/2, (c.W+bw)/2, (c.H+bh)/2)
	kit.Clear(c.Fore, box)
	kit.Fill(c.Back, box, c.Tint(pal.BG, 0.92))
	if c.Mono {
		kit.Fill(c.Back, box, pal.BG)
	}
	edge := pal.Mid
	if granted {
		edge = pal.Accent
	}
	kit.Box(c.Fore, box, max(1, c.U), edge)
	if c.Small() {
		// A bar filling across the window is all a small panel has room for.
		fillW := int(float64(box.Dx()-4) * kit.Span(c.P, 0.05, grantedAt))
		kit.Fill(c.Fore, image.Rect(box.Min.X+2, box.Min.Y+box.Dy()/3, box.Min.X+2+fillW, box.Max.Y-box.Dy()/3), edge)
		return
	}

	inner := box.Inset(max(2, c.U*3))
	title := c.TypeAtMost(max(8, bh/9))
	kit.Text(c.Fore, title, words.title, inner.Min.X, inner.Min.Y, pal.Mid)

	solved := kit.Span(c.P, 0.1, grantedAt-0.02)
	pw := texteffect.Decrypt(words.password, texteffect.Progress(solved), c.Seed)
	big := c.TypeForCols(len(words.password), inner.Dx(), max(8, bh*28/100))
	col := pal.Hi
	if granted {
		col = pal.Accent
	}
	py := inner.Min.Y + title.H() + max(2, bh/10)
	kit.TextC(c.Fore, big, pw, (inner.Min.X+inner.Max.X)/2, py, col)

	// Progress and attempts.
	barY := py + big.H() + max(3, bh/10)
	barH := max(2, c.U*3)
	kit.Fill(c.Back, image.Rect(inner.Min.X, barY, inner.Max.X, barY+barH), pal.Dim)
	kit.Fill(c.Fore, image.Rect(inner.Min.X, barY, inner.Min.X+int(float64(inner.Dx())*solved), barY+barH), edge)
	tries := uint32(c.T*91337) + texteffect.Hash(c.Seed, 7, 7)%1000
	if granted {
		tries = texteffect.Hash(c.Seed, 7, 7)
	}
	kit.Text(c.Fore, title, fmt.Sprintf("%s 0x%s", words.attempt, kit.Hex(tries, 8)), inner.Min.X, barY+barH+max(2, bh/16), pal.Mid)

	if granted {
		g := c.TypeForCols(len(words.verdict), c.W*90/100, max(8, c.H*10/100))
		y := box.Max.Y + max(3, c.H/20)
		if kit.Blink(c.T, 0.5) || c.P > grantedAt+0.06 {
			kit.TextC(c.Fore, g, words.verdict, c.W/2, y, pal.Accent)
		}
		if k := 1 - kit.Span(c.P, grantedAt, grantedAt+0.05); k > 0 && !c.Mono {
			kit.Fill(c.Fore, c.Fore.Rect, c.Tint(pal.Hi, 0.35*k))
		}
	}
}

// drawHexWall fills the panel with hex bytes, each churning at its own rate.
// Most are dim and sit on the backdrop; the odd one lights up.
func drawHexWall(c *kit.Canvas) {
	pal := c.Pal
	if c.Small() {
		// Specks, enough to read as data moving.
		for i := 0; i < c.W*c.H/6; i++ {
			x, y := c.Pick(c.W, uint32(i), 1), c.Pick(c.H, uint32(i), 2)
			if kit.Blink(c.T*3+c.Rnd(uint32(i), 3)*5, 1) {
				kit.Plot(c.Back, x, y, pal.Dim)
			}
		}
		return
	}
	t := c.TypeAtMost(max(8, c.H/24))
	cellW := t.Adv() * 3
	rowH := t.H() + max(1, t.H()/4)
	for row := 0; row*rowH < c.H; row++ {
		for col := 0; col*cellW < c.W; col++ {
			k := uint32(row*131 + col)
			rate := 2 + float64(c.Pick(7, k, 1))
			v := texteffect.Hash(c.Seed, k, uint32(c.T*rate)+uint32(c.Pick(9, k, 2)))
			dst, color := c.Back, pal.Dim
			if c.Pick(37, k, uint32(c.T*rate)) == 0 {
				dst, color = c.Fore, pal.Mid
			}
			kit.Text(dst, t, kit.Hex(v, 2), col*cellW, row*rowH, color)
		}
	}
}
