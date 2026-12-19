package styles

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/scale"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/sweep"
)

// TinyPanel is the shorter-side size below which the panel gets the slogan
// alone: no glow, outline, fringes, scanlines or (through the mode's
// wallpaper default) horizon. There is no room for decoration around text.
const TinyPanel = 48

const (
	// marginPct is the text box's inset from each panel edge.
	marginPct = 6
)

// billboardBuild is the adaptive engine every slogans style drives. It sets the
// frame's slogan (v.Frame) as large as the panel allows, rasterizes it into
// one panel-sized layer, and runs the frame's effects over it: halo, keyline,
// colour fringes, tearing, a scanning beam, fade and CRT collapse, then lays
// scanlines over the whole panel. Every animated value arrives resolved in the
// frame; this only places and draws.
func billboardBuild(v source.View, ctx style.StyleContext, p Params) style.ViewData {
	h := ctx.Hints()
	w, ht := h.PixelWidth, h.PixelHeight
	pal := paletteFor(v.Palette, ctx)
	vd := style.ViewData{Accent: sharedcolor.AccentOf(pal.accent)}
	f := v.Frame
	if w < 1 || ht < 1 || f.Final == "" || f.Text == "" {
		modekit.GuardEmptyItems(&vd)
		return vd
	}
	lk := kit.LookFor(ctx, v.Effects, TinyPanel)

	mx, my := w*marginPct/100, ht*marginPct/100
	if min(w, ht) < TinyPanel {
		mx, my = 0, 0
	}
	box := image.Rect(mx, my, w-mx, ht-my)
	maxScale := p.MaxScale
	if maxScale <= 0 {
		maxScale = defaultMaxScale
	}

	layer := image.NewRGBA(image.Rect(0, 0, w, ht))
	var block image.Rectangle // the text's own extent, for the beam
	var cellH, unit int
	native := nativeFaces(ctx)
	if set, ok := fitText(native, f.Final, box.Size(), maxScale); ok && p.Form != FormMarquee {
		block = drawSetting(layer, set, f, box, pal)
		cellH, unit = set.c.cellH(), set.c.scale
	} else {
		c := marqueeFace(native, box.Dy())
		block = drawMarquee(layer, c, f, box, pal)
		cellH, unit = c.cellH(), 1
	}

	screen := kit.Compose(nil, layer, lk, kit.Layers{
		Glow:          pal.glow,
		GlowRadius:    min(18, max(2, cellH/3)),
		ChromaDX:      chromaShift(cellH, f.Chroma),
		GhostL:        pal.ghostL,
		GhostR:        pal.ghostR,
		OutlineRadius: max(1, unit),
		Outline:       color.RGBA{0, 0, 0, 0xFF},
	}, f.Signal)
	screen = kit.Tear(screen, f.Signal)
	var beam *widgets.Sprite
	if f.ScanMode != source.ScanNone {
		beam = scanBeam(screen, f, block, cellH, pal, ctx)
	}
	screen = kit.Fade(screen, f.Signal, ctx, pal.flash)

	vd.Sprites = append(vd.Sprites, widgets.Sprite{Image: screen, Label: "slogan"})
	if beam != nil {
		beam.Z = 1
		vd.Sprites = append(vd.Sprites, *beam)
	}
	if lk.Scanlines {
		if sl := kit.Scanlines(ctx, w, ht); sl != nil {
			vd.Sprites = append(vd.Sprites, *sl)
		}
	}
	modekit.GuardEmptyItems(&vd)
	return vd
}

// drawSetting draws a fitted slogan into layer, block centered in box, and
// returns the block's extent.
func drawSetting(layer *image.RGBA, set setting, f source.Frame, box image.Rectangle, pal palette) image.Rectangle {
	c := set.c
	text := []rune(f.Text)
	blockH := c.blockH(len(set.lines))
	y0 := box.Min.Y + (box.Dy()-blockH)/2
	flush := box.Min.X + (box.Dx()-c.width(set.widest()))/2
	var block image.Rectangle
	for i, ln := range set.lines {
		x := flush
		if !set.left {
			x = box.Min.X + (box.Dx()-c.width(ln.n()))/2
		}
		y := y0 + i*(c.cellH()+c.gap())
		drawLine(layer, c, slice(text, ln.start, ln.end), image.Pt(x, y), pal.text)
		block = block.Union(image.Rect(x, y, x+c.width(ln.n()), y+c.cellH()))

		if f.Cursor >= 0 && f.CursorLit && cursorOnLine(set.lines, i, f.Cursor) {
			cx := x + min(f.Cursor-ln.start, ln.n())*c.adv()
			draw.Draw(layer, image.Rect(cx, y, cx+c.glyphW(), y+c.cellH()),
				image.NewUniform(pal.cursor), image.Point{}, draw.Src)
		}
	}
	return block
}

// cursorOnLine reports whether the cursor at rune index at sits on line i: the
// last line starting at or before it.
func cursorOnLine(lines []span, i, at int) bool {
	if lines[i].start > at {
		return false
	}
	return i == len(lines)-1 || lines[i+1].start > at
}

// drawMarquee draws the slogan on one line scrolling right to left across box,
// at the frame's scroll position, and returns the visible extent. A settled
// frame shows the start of the slogan, centered when it fits.
func drawMarquee(layer *image.RGBA, c candidate, f source.Frame, box image.Rectangle, pal palette) image.Rectangle {
	text := []rune(f.Text)
	tw := c.width(len([]rune(f.Final)))
	x := box.Max.X - int(math.Round(float64(f.Scroll)*float64(tw+box.Dx())))
	if f.Settled {
		x = box.Min.X + max(0, (box.Dx()-tw)/2)
	}
	y := box.Min.Y + (box.Dy()-c.cellH())/2
	drawLine(layer, c, text, image.Pt(x, y), pal.text)
	return image.Rect(x, y, x+tw, y+c.cellH()).Intersect(box)
}

func slice(r []rune, start, end int) []rune {
	start = min(max(start, 0), len(r))
	end = min(max(end, start), len(r))
	return r[start:end]
}

// drawLine draws one line of glyphs into layer at at, shaded top to bottom of
// its letters through the palette gradient, then blown up to the candidate's
// scale. Line breaks draw as spaces.
func drawLine(layer *image.RGBA, c candidate, seg []rune, at image.Point, stops []stop) {
	if len(seg) == 0 {
		return
	}
	m := c.m
	img := image.NewRGBA(image.Rect(0, 0, (len(seg)-1)*m.GlyphAdvance+m.GlyphWidth, m.GlyphHeight))
	for k, r := range seg {
		if r == '\n' {
			continue
		}
		font.DrawGlyph(img, c.face, r, k*m.GlyphAdvance, 0, white)
	}
	shade(img, stops)
	var src image.Image = img
	if c.scale > 1 {
		src = scale.NearestNeighbor(img, img.Rect.Dx()*c.scale, img.Rect.Dy()*c.scale)
	}
	b := src.Bounds()
	draw.Draw(layer, image.Rect(at.X, at.Y, at.X+b.Dx(), at.Y+b.Dy()), src, b.Min, draw.Over)
}

// shade recolors the lit pixels of a line through the gradient, mapped over the
// rows the letters actually cover (cap tops to descenders), so the bands of the
// gradient land on the letters whatever the face's blank rows.
func shade(img *image.RGBA, stops []stop) {
	top, bottom := -1, -1
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			if img.RGBAAt(x, y).A != 0 {
				if top < 0 {
					top = y
				}
				bottom = y
				break
			}
		}
	}
	if top < 0 {
		return
	}
	span := float64(max(1, bottom-top))
	for y := top; y <= bottom; y++ {
		c := shadeAt(stops, float64(y-top)/span)
		for x := 0; x < img.Rect.Dx(); x++ {
			if img.RGBAAt(x, y).A != 0 {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

// chromaShift is how far the fringes sit from the text: a resting pixel on
// text big enough to carry it, flaring up to four units during a glitch.
func chromaShift(cellH int, flare float64) int {
	u := max(1, cellH/14)
	rest := 0.0
	if cellH >= 16 {
		rest = 1
	}
	return int(math.Round(float64(u) * (rest + 3*flare)))
}

// scanBeam clips screen to the part the beam has revealed (or not yet erased)
// and returns the beam itself, travelling down over the text block.
func scanBeam(screen *image.RGBA, f source.Frame, block image.Rectangle, cellH int, pal palette, ctx style.StyleContext) *widgets.Sprite {
	pad := max(2, cellH/3)
	area := image.Rect(0, block.Min.Y-pad, screen.Rect.Dx(), block.Max.Y+pad).Intersect(screen.Rect)
	cfg := sweep.ScanlineConfig{
		Bounds:    area,
		Direction: sweep.Down,
		Thickness: max(2, cellH/10),
		Trail:     max(4, area.Dy()/3),
		Color:     pal.beam,
		Dissolve:  texteffect.FadeStyleFor(ctx.Cap()) == texteffect.Dissolve,
	}
	head := area.Min.Y + sweep.Travelled(cfg, f.Scan)
	clear := image.Rect(0, head, screen.Rect.Dx(), screen.Rect.Dy()) // not yet revealed
	if f.ScanMode == source.ScanErase {
		clear = image.Rect(0, 0, screen.Rect.Dx(), head) // already wiped
	}
	draw.Draw(screen, clear, image.Transparent, image.Point{}, draw.Src)
	return sweep.Scanline(cfg, f.Scan)
}
