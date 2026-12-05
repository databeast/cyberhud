// Package scenes holds the drawing of the attract_hacking mode's scenes: each
// one a pure function of how far through its run it is, drawn onto a Canvas.
//
// A Canvas has two layers. Back is opaque: the scene's wallpaper, fills and
// dim structure. Fore starts transparent and holds what should glow: bright
// lines, text and lit shapes. The styles compose them as Back, then the glow,
// colour fringes and keyline of Fore, then Fore itself, and run the frame's
// transition effects over the result.
//
// Nothing here reads a clock. A scene is given the seconds into its run (T),
// the fraction of it (P), a seed, and the frame instant for the shared
// backdrop widgets, so the same inputs always give the same pixels.
package scenes

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/scale"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Flavor is the mood a scene belongs to.
type Flavor string

const (
	// Retro is cassette-futurism: phosphor tubes, tape decks, dials.
	Retro Flavor = "retro"
	// Hollywood is the over-the-top movie hack: pop-ups, progress bars,
	// brute-forced passwords.
	Hollywood Flavor = "hollywood"
	// Edge is near-future cyberpunk: neon, node graphs, city skylines.
	Edge Flavor = "edge"
)

// Palette is one scene's colors. Every color is opaque.
type Palette struct {
	// BG is the backdrop; Dim faint structure; Mid body; Hi the brightest
	// text and lines.
	BG, Dim, Mid, Hi color.RGBA
	// Accent is the scene's highlight; Warn its alarm.
	Accent, Warn color.RGBA
	// Glow is the halo around lit shapes (its alpha is the halo's strength);
	// GhostL and GhostR are the colour fringes either side of them.
	Glow, GhostL, GhostR color.RGBA
}

// RGB is an opaque color from 0xRRGGBB.
func RGB(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xFF}
}

// RGBA is a color from 0xRRGGBB at alpha a.
func RGBA(v uint32, a uint8) color.RGBA {
	c := RGB(v)
	c.A = a
	return c
}

var white = RGB(0xFFFFFF)
var black = RGB(0x000000)

// monochrome is p as a 1-bit panel can show it: everything lit is white.
func monochrome(p Palette) Palette {
	return Palette{
		BG: black, Dim: white, Mid: white, Hi: white, Accent: white, Warn: white,
		Glow: white, GhostL: white, GhostR: white,
	}
}

// Scene is one scene of the show.
type Scene struct {
	// ID names the scene in frames and logs.
	ID string
	// Flavor is the scene's mood, for the policy's flavor mix.
	Flavor Flavor
	// Palette is the scene's colors.
	Palette Palette
	// Poster is how far through its run the scene is at its best still, shown
	// by panels too slow to animate.
	Poster float64
	// Draw paints the scene at the canvas's progress.
	Draw func(c *Canvas)
}

// Canvas is what a scene draws on, and the time it draws at.
type Canvas struct {
	// W and H are the panel's pixel size.
	W, H int
	// Back is the opaque backdrop layer; Fore the transparent glowing layer.
	Back, Fore *image.RGBA
	// P is how far through the scene's run it is, 0..1. T is the same in
	// seconds. At is the frame instant for the shared backdrop widgets; zero
	// on a panel that does not animate.
	P, T float64
	At   time.Time
	// Seed varies the scene's random choices from run to run.
	Seed uint32
	// Pal is the scene's palette, all white on a 1-bit panel.
	Pal Palette
	// Mono is set on a 1-bit panel: no translucency, no dim grays.
	Mono bool
	// U is the panel's drawing unit: one for a small panel, growing with the
	// shorter side, so strokes and gaps stay in proportion.
	U int
}

// NewCanvas returns an empty canvas for the scene's palette.
func NewCanvas(w, h int, s Scene, mono bool) *Canvas {
	w, h = max(w, 1), max(h, 1)
	c := &Canvas{
		W: w, H: h,
		Back: image.NewRGBA(image.Rect(0, 0, w, h)),
		Fore: image.NewRGBA(image.Rect(0, 0, w, h)),
		Pal:  s.Palette,
		Mono: mono,
		U:    max(1, min(w, h)/100),
	}
	if mono {
		c.Pal = monochrome(s.Palette)
	}
	draw.Draw(c.Back, c.Back.Rect, image.NewUniform(c.Pal.BG), image.Point{}, draw.Src)
	return c
}

// Small reports a panel too small for text or fine detail.
func (c *Canvas) Small() bool { return min(c.W, c.H) < 48 }

// Tiny reports a panel of a few dozen pixels, where only a shape reads.
func (c *Canvas) Tiny() bool { return min(c.W, c.H) < 20 }

// Rnd is a deterministic number in [0, 1) from the scene's seed and keys.
func (c *Canvas) Rnd(a, b uint32) float64 {
	return float64(texteffect.Hash(c.Seed, a, b)%100000) / 100000
}

// Pick is a deterministic integer in [0, n) from the seed and keys.
func (c *Canvas) Pick(n int, a, b uint32) int {
	if n <= 1 {
		return 0
	}
	return int(texteffect.Hash(c.Seed, a, b) % uint32(n))
}

// Tint is col at alpha a (0..1). A 1-bit panel has no translucency, so there
// it is col unchanged.
func (c *Canvas) Tint(col color.RGBA, a float64) color.RGBA {
	if c.Mono {
		return col
	}
	col.A = uint8(math.Round(255 * math.Max(0, math.Min(1, a))))
	return col
}

// Mix is the color between a and b at t (0..1); on a 1-bit panel the nearer one.
func (c *Canvas) Mix(a, b color.RGBA, t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	if c.Mono {
		if t < 0.5 {
			return a
		}
		return b
	}
	m := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 0xFF}
}

// Plot paints one pixel of img with col, blending when col is translucent.
func Plot(img *image.RGBA, x, y int, col color.RGBA) {
	if !image.Pt(x, y).In(img.Rect) || col.A == 0 {
		return
	}
	i := img.PixOffset(x, y)
	if col.A == 255 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = col.R, col.G, col.B, 255
		return
	}
	a := uint32(col.A)
	inv := 255 - a
	img.Pix[i] = uint8(uint32(col.R)*a/255 + uint32(img.Pix[i])*inv/255)
	img.Pix[i+1] = uint8(uint32(col.G)*a/255 + uint32(img.Pix[i+1])*inv/255)
	img.Pix[i+2] = uint8(uint32(col.B)*a/255 + uint32(img.Pix[i+2])*inv/255)
	img.Pix[i+3] = uint8(a + uint32(img.Pix[i+3])*inv/255)
}

// Fill paints a rectangle.
func Fill(img *image.RGBA, r image.Rectangle, col color.RGBA) {
	r = r.Intersect(img.Rect)
	if r.Empty() || col.A == 0 {
		return
	}
	if col.A == 255 {
		draw.Draw(img, r, image.NewUniform(col), image.Point{}, draw.Src)
		return
	}
	draw.Draw(img, r, image.NewUniform(color.NRGBA{col.R, col.G, col.B, col.A}), image.Point{}, draw.Over)
}

// Clear makes a rectangle of img transparent.
func Clear(img *image.RGBA, r image.Rectangle) {
	r = r.Intersect(img.Rect)
	if !r.Empty() {
		draw.Draw(img, r, image.Transparent, image.Point{}, draw.Src)
	}
}

// Frame paints a rectangle's outline, th pixels thick, inside r.
func Frame(img *image.RGBA, r image.Rectangle, th int, col color.RGBA) {
	th = max(1, th)
	Fill(img, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+th), col)
	Fill(img, image.Rect(r.Min.X, r.Max.Y-th, r.Max.X, r.Max.Y), col)
	Fill(img, image.Rect(r.Min.X, r.Min.Y+th, r.Min.X+th, r.Max.Y-th), col)
	Fill(img, image.Rect(r.Max.X-th, r.Min.Y+th, r.Max.X, r.Max.Y-th), col)
}

// Line paints a line th pixels thick.
func Line(img *image.RGBA, x0, y0, x1, y1, th int, col color.RGBA) {
	th = max(1, th)
	dx, dy := absInt(x1-x0), -absInt(y1-y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for guard := 0; guard < 1<<16; guard++ {
		Fill(img, image.Rect(x0-th/2, y0-th/2, x0-th/2+th, y0-th/2+th), col)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

// Disc paints a filled circle.
func Disc(img *image.RGBA, cx, cy, r int, col color.RGBA) {
	Ring(img, cx, cy, 0, r, col)
}

// Ring paints the band between radii inner and outer around (cx, cy).
func Ring(img *image.RGBA, cx, cy, inner, outer int, col color.RGBA) {
	if outer < 1 {
		return
	}
	o2, i2 := outer*outer, inner*inner
	for y := max(cy-outer, 0); y <= min(cy+outer, img.Rect.Dy()-1); y++ {
		for x := max(cx-outer, 0); x <= min(cx+outer, img.Rect.Dx()-1); x++ {
			d := (x-cx)*(x-cx) + (y-cy)*(y-cy)
			if d <= o2 && (inner <= 0 || d >= i2) {
				Plot(img, x, y, col)
			}
		}
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// The faces text is set in: spleen first, then terminus, tallest first.
var (
	faceOnce sync.Once
	faceList []font.Face
)

func faces() []font.Face {
	faceOnce.Do(func() {
		for _, f := range font.List() {
			id := strings.ToLower(f.ID())
			if strings.HasPrefix(id, "spleen-") || strings.HasPrefix(id, "terminus-") {
				faceList = append(faceList, f)
			}
		}
		sort.SliceStable(faceList, func(i, j int) bool {
			a, b := faceList[i], faceList[j]
			if a.Metrics().GlyphHeight != b.Metrics().GlyphHeight {
				return a.Metrics().GlyphHeight > b.Metrics().GlyphHeight
			}
			return strings.HasPrefix(strings.ToLower(a.ID()), "spleen-") && !strings.HasPrefix(strings.ToLower(b.ID()), "spleen-")
		})
	})
	return faceList
}

// Type is a face at a whole-number scale.
type Type struct {
	Face  font.Face
	Scale int
}

// Adv is the advance of one glyph in pixels; GlyphW the width of one; H the
// height.
func (t Type) Adv() int    { return t.Face.Metrics().GlyphAdvance * t.Scale }
func (t Type) GlyphW() int { return t.Face.Metrics().GlyphWidth * t.Scale }
func (t Type) H() int      { return t.Face.Metrics().GlyphHeight * t.Scale }

// Width is the pixel width of n glyphs.
func (t Type) Width(n int) int {
	if n <= 0 {
		return 0
	}
	return (n-1)*t.Adv() + t.GlyphW()
}

// TypeAtMost is the tallest type no taller than h pixels, blown up to a whole
// multiple of the tallest face when h allows; the smallest face when none is
// short enough.
func TypeAtMost(h int) Type {
	fs := faces()
	if len(fs) == 0 {
		return Type{Face: font.Default(), Scale: 1}
	}
	for _, f := range fs {
		if f.Metrics().GlyphHeight <= h {
			s := 1
			if f.ID() == fs[0].ID() {
				s = max(1, min(h/f.Metrics().GlyphHeight, 4))
			}
			return Type{Face: f, Scale: s}
		}
	}
	return Type{Face: fs[len(fs)-1], Scale: 1}
}

// TypeForCols is the tallest type, no taller than maxH, that sets cols glyphs
// within width pixels.
func TypeForCols(cols, width, maxH int) Type {
	for h := maxH; h > 0; h-- {
		t := TypeAtMost(h)
		if t.Width(cols) <= width || t.H() <= 8 {
			return t
		}
		h = t.H() // jump to the next shorter face
	}
	return TypeAtMost(8)
}

// Text draws s with its top-left at (x, y) and returns its width. Text is
// clipped at the image edge, never cut short with an ellipsis.
func Text(img *image.RGBA, t Type, s string, x, y int, col color.RGBA) int {
	n := len([]rune(s))
	if n == 0 || t.Face == nil {
		return 0
	}
	w := t.Width(n)
	if x >= img.Rect.Dx() || y >= img.Rect.Dy() || x+w <= 0 || y+t.H() <= 0 {
		return w
	}
	if t.Scale == 1 {
		font.DrawText(img, t.Face, s, x, y, col, img.Rect.Dx())
		return w
	}
	m := t.Face.Metrics()
	tmp := image.NewRGBA(image.Rect(0, 0, (n-1)*m.GlyphAdvance+m.GlyphWidth, m.GlyphHeight))
	font.DrawText(tmp, t.Face, s, 0, 0, col, tmp.Rect.Dx())
	var big image.Image = scale.NearestNeighbor(tmp, tmp.Rect.Dx()*t.Scale, tmp.Rect.Dy()*t.Scale)
	b := big.Bounds()
	draw.Draw(img, image.Rect(x, y, x+b.Dx(), y+b.Dy()), big, b.Min, draw.Over)
	return w
}

// TextC draws s centered on cx.
func TextC(img *image.RGBA, t Type, s string, cx, y int, col color.RGBA) {
	Text(img, t, s, cx-t.Width(len([]rune(s)))/2, y, col)
}

// Gray is a gray of level v (0..255).
func Gray(v uint8) color.RGBA { return color.RGBA{v, v, v, 0xFF} }

// Smooth is t eased between 0 and 1.
func Smooth(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	return t * t * (3 - 2*t)
}

// Span is how far p is through [a, b], clamped 0..1.
func Span(p, a, b float64) float64 {
	if b <= a {
		if p >= b {
			return 1
		}
		return 0
	}
	return math.Max(0, math.Min(1, (p-a)/(b-a)))
}

// Blink is true for the first half of each period, in seconds.
func Blink(t, period float64) bool {
	return math.Mod(t, period) < period/2
}

// Hex is n hex digits of v.
func Hex(v uint32, n int) string {
	const digits = "0123456789ABCDEF"
	b := make([]byte, n)
	for i := n - 1; i >= 0; i-- {
		b[i] = digits[v&0xF]
		v >>= 4
	}
	return string(b)
}

// Arc paints the part of the band between radii inner and outer that lies
// between angles a0 and a1, in radians clockwise from three o'clock. A span of
// a full turn or more is the whole ring.
func Arc(img *image.RGBA, cx, cy, inner, outer int, a0, a1 float64, col color.RGBA) {
	if outer < 1 || a1 <= a0 {
		return
	}
	const turn = 2 * math.Pi
	span := a1 - a0
	o2, i2 := outer*outer, inner*inner
	for y := max(cy-outer, 0); y <= min(cy+outer, img.Rect.Dy()-1); y++ {
		for x := max(cx-outer, 0); x <= min(cx+outer, img.Rect.Dx()-1); x++ {
			d := (x-cx)*(x-cx) + (y-cy)*(y-cy)
			if d > o2 || (inner > 0 && d < i2) {
				continue
			}
			if span < turn {
				rel := math.Mod(math.Atan2(float64(y-cy), float64(x-cx))-a0, turn)
				if rel < 0 {
					rel += turn
				}
				if rel > span {
					continue
				}
			}
			Plot(img, x, y, col)
		}
	}
}

// Type is the tallest type no taller than pct percent of the panel height, and
// never shorter than the smallest face.
func (c *Canvas) Type(pct int) Type { return TypeAtMost(max(8, c.H*pct/100)) }

var registry = []Scene{
	Terminal, Reels, HexCrack, Popups, NetMap, Skyline,
	ICEBreaker, DroneHUD, PunchTape, Biometric, ImIn, NeonStreet, Biohazard, FlyThrough, FrontPanel,
}

// All is every scene, in a fixed order.
func All() []Scene { return append([]Scene(nil), registry...) }

// ByID is the scene named id.
func ByID(id string) (Scene, bool) {
	for _, s := range registry {
		if s.ID == id {
			return s, true
		}
	}
	return Scene{}, false
}

// InFlavor is the scenes of one flavor, or every scene for any other value.
func InFlavor(f string) []Scene {
	var out []Scene
	for _, s := range registry {
		if f == "" || f == "any" || string(s.Flavor) == f {
			out = append(out, s)
		}
	}
	return out
}
