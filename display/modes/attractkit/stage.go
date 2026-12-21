package attractkit

import (
	"math"

	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/widgets"
)

// TinyPanel is the shorter-side size below which a scene's panel gets the bare
// picture: no glow, fringes or scanlines. There is no room for decoration.
const TinyPanel = 24

// Stage is the engine every attract-scene style drives. It draws the scene at
// the panel's size onto a canvas at the frame's moment, composes the scene's
// glowing layer over its backdrop with halo and colour fringes, and runs the
// frame's transition effects over the picture: tearing, fade and CRT collapse,
// then lays scanlines over the whole panel. Every animated value arrives
// resolved in the frame; this only places and draws.
func Stage(sc Scene, f Frame, ctx style.StyleContext, fx Effects) style.ViewData {
	h := ctx.Hints()
	w, ht := h.PixelWidth, h.PixelHeight
	vd := style.ViewData{Accent: sharedcolor.AccentOf(sc.Palette.Accent)}
	if w < 1 || ht < 1 || f.Fade.Clamp() >= 1 {
		modekit.GuardEmptyItems(&vd)
		return vd
	}
	mono := texteffect.FadeStyleFor(ctx.Cap()) == texteffect.Dissolve
	c := NewCanvas(w, ht, sc, mono)
	c.P, c.T, c.Seed = f.P, f.T, f.Seed
	c.Depth = ctx.Cap().Depth()
	c.At = FrameTime(ctx)
	c.Faces = sceneFaces(ctx)
	sc.Draw(c)
	vd.Accent = sharedcolor.AccentOf(c.Pal.Accent)

	lk := LookFor(ctx, fx, TinyPanel)
	screen := Compose(c.Back, c.Fore, lk, Layers{
		Glow:       c.Pal.Glow,
		GlowRadius: min(14, max(2, min(w, ht)/40)),
		ChromaDX:   chromaShift(min(w, ht), sc.FringeUnit, f.Chroma),
		GhostL:     c.Pal.GhostL,
		GhostR:     c.Pal.GhostR,
	}, f.Signal)
	screen = Tear(screen, f.Signal)
	screen = Fade(screen, f.Signal, ctx, c.Pal.Hi)
	vd.Sprites = append(vd.Sprites, widgets.Sprite{Image: screen, Label: sc.ID})

	if lk.Scanlines {
		if s := Scanlines(ctx, w, ht); s != nil {
			vd.Sprites = append(vd.Sprites, *s)
		}
	}
	modekit.GuardEmptyItems(&vd)
	return vd
}

// StageBuild is the engine a style of a mode with no knobs of its own
// drives: Stage on the view's scene, at the frame's moment, with the view's
// effect switches. Every animated value arrives resolved in the frame; this
// only places and draws.
func StageBuild(v View, ctx style.StyleContext, _ Params) style.ViewData {
	return Stage(v.Scene, v.Frame, ctx, v.Effects)
}

// chromaShift is how far the fringes sit from the picture: a resting unit on
// a panel big enough to carry it, flaring up to four units during a glitch.
// The unit is the scene's own when set, else it grows with the panel.
func chromaShift(side, unit int, flare float64) int {
	u := max(1, side/120)
	if unit > 0 {
		u = unit
	}
	rest := 0.0
	if side >= 100 {
		rest = 1
	}
	return int(math.Round(float64(u) * (rest + 3*flare)))
}
