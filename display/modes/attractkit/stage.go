package attractkit

import (
	"hash/fnv"
	"image"
	"image/color"
	"image/draw"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/postfx"
)

// scanlineRoll is the period of the scanlines' rolling band.
const scanlineRoll = 7 * time.Second

// TinyPanel is the shorter-side size below which a panel gets the bare scene:
// no glow, fringes or scanlines. There is no room for decoration.
const TinyPanel = 24

// IsFast reports whether the panel refreshes fast enough to animate.
func IsFast(hints textlayout.TextHints) bool {
	return style.Capability(hints.Capability).Fast()
}

// CacheKey fingerprints the visible frame. On a fast panel the scene moves
// every frame, so the key carries the frame tick and the region redraws each
// step. A slow panel's frame changes only with the run.
func CacheKey(f Frame, now time.Time, fast bool, fingerprint string) uint32 {
	h := fnv.New32a()
	if fast && !now.IsZero() {
		tick := now.UnixNano() / int64(FrameTick)
		_, _ = h.Write([]byte{byte(tick), byte(tick >> 8), byte(tick >> 16), byte(tick >> 24)})
	}
	return region.CalcRegionCacheKey(fingerprint, f.Cycle, h.Sum32())
}

// look is which pixel effects a panel gets. Tinted and translucent effects need
// gray levels; animated overlays need a fast panel; everything decorative needs
// room around the picture.
type look struct {
	glow, chroma, scanlines bool
}

func lookFor(ctx style.StyleContext, fx Effects) look {
	h := ctx.Hints()
	roomy := min(h.PixelWidth, h.PixelHeight) >= TinyPanel
	mono := ctx.Cap().FadeStyle() == texteffect.Dissolve
	return look{
		glow:      roomy && !mono && fx.Glow(),
		chroma:    roomy && ctx.Cap() >= style.ColorSlow && fx.Chroma(),
		scanlines: roomy && !mono && ctx.Cap().Fast() && fx.Scanlines(),
	}
}

// Stage is the engine every attract-scene style drives. It draws the scene at
// the panel's size onto a canvas at the frame's moment, composes the scene's
// glowing layer over its backdrop with halo and colour fringes, and runs the
// frame's transition effects over the picture: tearing, fade and CRT collapse,
// then lays scanlines over the whole panel. Every animated value arrives
// resolved in the frame; this only places and draws.
func Stage(sc Scene, f Frame, ctx style.StyleContext, fx Effects) style.ViewData {
	h := ctx.Hints()
	w, ht := h.PixelWidth, h.PixelHeight
	vd := style.ViewData{Accent: sc.Palette.Accent}
	if w < 1 || ht < 1 || f.Fade.Clamp() >= 1 {
		style.GuardEmptyItems(&vd)
		return vd
	}
	mono := ctx.Cap().FadeStyle() == texteffect.Dissolve
	c := NewCanvas(w, ht, sc, mono)
	c.P, c.T, c.Seed = f.P, f.T, f.Seed
	c.At = frameTime(ctx)
	sc.Draw(c)
	vd.Accent = c.Pal.Accent

	lk := lookFor(ctx, fx)
	screen := compose(c, lk, f)
	if f.Tear > 0 {
		screen = postfx.Tear(screen, f.Tear, f.TearSeed, max(2, w/10))
	}
	texteffect.Apply(screen, image.Point{}, f.Fade, ctx.Cap().FadeStyle())
	if f.Collapse > 0 {
		screen = postfx.Collapse(screen, f.Collapse, c.Pal.Hi)
	}
	vd.Sprites = append(vd.Sprites, widgets.Sprite{Image: screen, Label: sc.ID})

	if lk.scanlines {
		if s := postfx.Scanlines(postfx.ScanlinesConfig{
			Bounds: image.Rect(0, 0, w, ht),
			Pitch:  max(2, ht/100),
			Roll:   scanlineRoll,
		}, frameTime(ctx)); s != nil {
			s.Z = 2
			vd.Sprites = append(vd.Sprites, *s)
		}
	}
	style.GuardEmptyItems(&vd)
	return vd
}

// compose stacks the scene's glowing layer over its backdrop, bottom first:
// the breathing halo, the colour fringes, then the layer itself.
func compose(c *Canvas, lk look, f Frame) *image.RGBA {
	screen := image.NewRGBA(c.Back.Rect)
	draw.Draw(screen, screen.Rect, c.Back, image.Point{}, draw.Src)
	over := func(img *image.RGBA) { draw.Draw(screen, screen.Rect, img, image.Point{}, draw.Over) }
	if lk.glow && f.Glow > 0 {
		over(postfx.Glow(c.Fore, min(14, max(2, min(c.W, c.H)/40)), withStrength(c.Pal.Glow, f.Glow)))
	}
	if lk.chroma {
		if dx := chromaShift(min(c.W, c.H), f.Chroma); dx > 0 {
			over(postfx.Chroma(c.Fore, dx, c.Pal.GhostL, c.Pal.GhostR))
		}
	}
	over(c.Fore)
	return screen
}

// chromaShift is how far the fringes sit from the picture: a resting pixel on
// a panel big enough to carry it, flaring up to four units during a glitch.
func chromaShift(side int, flare float64) int {
	u := max(1, side/120)
	rest := 0.0
	if side >= 100 {
		rest = 1
	}
	return int(math.Round(float64(u) * (rest + 3*flare)))
}

// withStrength scales c's alpha by k (0..1).
func withStrength(c color.RGBA, k float64) color.RGBA {
	c.A = uint8(math.Round(float64(c.A) * math.Max(0, math.Min(1, k))))
	return c
}

// frameTime is the instant overlays animate at: the frame time on a fast
// panel, the zero time (settled) on a slow one.
func frameTime(ctx style.StyleContext) time.Time {
	if !ctx.Cap().Fast() {
		return time.Time{}
	}
	return ctx.FrameTime()
}
