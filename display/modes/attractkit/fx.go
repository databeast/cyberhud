package attractkit

import (
	"hash"
	"image"
	"image/color"
	"image/draw"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/postfx"
)

// The effect stack shared by the attract modes that draw into a glowing layer
// and put the old-screen effects over it: halo, colour fringes, a dark keyline,
// sync tearing, fades, CRT collapse and scanlines. A mode draws its picture,
// asks LookFor which effects its panel gets, and runs the picture through
// Compose, Tear, Fade and Scanlines. Every effect is a pure function of the
// frame's Signal, so the same inputs always give the same pixels.

// Signal is the state of the picture's signal in one frame: the transition and
// glitch effects the styles apply. Its zero value is no effect at all, apart
// from Glow, which is the halo's strength and so is 1 for a settled frame.
type Signal struct {
	// Fade is how far the whole picture has faded (flicker, dissolve).
	Fade texteffect.Fade
	// Tear is how strongly the signal tears, 0..1; TearSeed picks the tear's
	// pattern and changes as the tear jumps.
	Tear     float64
	TearSeed uint32
	// Chroma is extra colour fringing, 0..1, on top of the resting fringe.
	Chroma float64
	// Glow is the phosphor halo's strength, 0..1.
	Glow float64
	// Collapse is a CRT power-off, 0 (picture whole) to 1 (dark). Running it
	// backward is the tube warming up.
	Collapse texteffect.Progress
}

// Look is which pixel effects a panel gets. Tinted and translucent effects need
// gray levels; animated overlays need a fast panel; everything decorative needs
// room around the picture.
type Look struct {
	Glow, Chroma, Outline, Scanlines bool
}

// LookFor is the effects the panel in ctx gets under the policy's switches. A
// panel whose shorter side is under tiny pixels gets none: there is no room
// for decoration around the picture.
func LookFor(ctx style.StyleContext, fx Effects, tiny int) Look {
	h := ctx.Hints()
	roomy := min(h.PixelWidth, h.PixelHeight) >= tiny
	mono := ctx.Cap().FadeStyle() == texteffect.Dissolve
	return Look{
		Glow:      roomy && !mono && fx.Glow(),
		Chroma:    roomy && ctx.Cap() >= style.ColorSlow && fx.Chroma(),
		Outline:   roomy,
		Scanlines: roomy && !mono && ctx.Cap().Fast() && fx.Scanlines(),
	}
}

// Layers is how the companions of the picture are drawn beneath it.
type Layers struct {
	// Glow is the halo's color, its alpha the halo's full strength; GlowRadius
	// how far it spreads.
	Glow       color.RGBA
	GlowRadius int
	// ChromaDX is how far the colour fringes sit from the picture, 0 for
	// none; GhostL and GhostR are their colors.
	ChromaDX       int
	GhostL, GhostR color.RGBA
	// OutlineRadius is the dark keyline's width, 0 for none; Outline its color.
	OutlineRadius int
	Outline       color.RGBA
}

// Compose stacks the picture (fore) over base, bottom first: the breathing
// halo, the keyline, the colour fringes, then the picture. A nil base is
// transparent, for a picture composed over wallpaper the framework draws.
func Compose(base, fore *image.RGBA, lk Look, l Layers, s Signal) *image.RGBA {
	screen := image.NewRGBA(fore.Rect)
	if base != nil {
		draw.Draw(screen, screen.Rect, base, image.Point{}, draw.Src)
	}
	over := func(img *image.RGBA) { draw.Draw(screen, screen.Rect, img, image.Point{}, draw.Over) }
	if lk.Glow && s.Glow > 0 {
		over(postfx.Glow(fore, l.GlowRadius, WithStrength(l.Glow, s.Glow)))
	}
	if lk.Outline && l.OutlineRadius > 0 {
		over(postfx.Outline(fore, l.OutlineRadius, l.Outline))
	}
	if lk.Chroma && l.ChromaDX > 0 {
		over(postfx.Chroma(fore, l.ChromaDX, l.GhostL, l.GhostR))
	}
	over(fore)
	return screen
}

// Tear shifts bands of the picture sideways by the signal's tear, or returns
// it as it is when the signal does not tear.
func Tear(screen *image.RGBA, s Signal) *image.RGBA {
	if s.Tear <= 0 {
		return screen
	}
	return postfx.Tear(screen, s.Tear, s.TearSeed, max(2, screen.Rect.Dx()/10))
}

// Fade fades the picture by the signal's fade and runs its CRT collapse, the
// white-hot line of which is flash.
func Fade(screen *image.RGBA, s Signal, ctx style.StyleContext, flash color.RGBA) *image.RGBA {
	texteffect.Apply(screen, image.Point{}, s.Fade, ctx.Cap().FadeStyle())
	if s.Collapse > 0 {
		screen = postfx.Collapse(screen, s.Collapse, flash)
	}
	return screen
}

// Scanlines is the CRT scanline overlay for a w by h panel, with its slow
// rolling band, drawn above everything else; nil when the panel has no room.
func Scanlines(ctx style.StyleContext, w, h int) *widgets.Sprite {
	s := postfx.Scanlines(postfx.ScanlinesConfig{
		Bounds: image.Rect(0, 0, w, h),
		Pitch:  max(2, h/100),
		Roll:   scanlineRoll,
	}, FrameTime(ctx))
	if s != nil {
		s.Z = 2
	}
	return s
}

// scanlineRoll is the period of the scanlines' rolling band.
const scanlineRoll = 7 * time.Second

// FrameTime is the instant overlays animate at: the frame time on a fast
// panel, the zero time (settled) on a slow one.
func FrameTime(ctx style.StyleContext) time.Time {
	if !ctx.Cap().Fast() {
		return time.Time{}
	}
	return ctx.FrameTime()
}

// WithStrength scales c's alpha by k (0..1).
func WithStrength(c color.RGBA, k float64) color.RGBA {
	c.A = uint8(math.Round(float64(c.A) * math.Max(0, math.Min(1, k))))
	return c
}

// WriteTick writes the frame tick of now into h when the panel is fast, so a
// cache key sees a moving frame at the granularity of FrameTick. A zero now or
// a slow panel writes nothing: the frame is still.
func WriteTick(h hash.Hash32, now time.Time, fast bool) {
	if !fast || now.IsZero() {
		return
	}
	tick := now.UnixNano() / int64(FrameTick)
	_, _ = h.Write([]byte{byte(tick), byte(tick >> 8), byte(tick >> 16), byte(tick >> 24)})
}
