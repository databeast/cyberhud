package main

import (
	"fmt"
	"image"
	"image/draw"
	"sort"
	"strings"
	"time"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets/backdrop"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// Title cards are an attract scene at the video's size, run through the
// attract modes' shared engine (attractkit.Stage) on a color, fast panel: each
// card powers on, glitches in or flickers on like neon, holds with the halo
// breathing and the odd signal glitch, then leaves through its own exit. The
// title decrypts out of scrambled glyphs and the summary types itself out.

// cardPalette is the attract_slogans "sunset" scheme: gold text over a hot
// pink horizon, fringed red and violet.
var cardPalette = kit.Palette{
	BG:     kit.RGB(0x0B0612),
	Dim:    kit.RGB(0x3A1E4A),
	Mid:    kit.RGB(0xF2E6F7),
	Hi:     kit.RGB(0xFFD27A),
	Accent: kit.RGB(0xFF2D95),
	Warn:   kit.RGB(0xFF3F3F),
	Glow:   kit.RGBA(0xFF2E88, 0xB0),
	GhostL: kit.RGB(0xFF2A3A),
	GhostR: kit.RGB(0x8C3CFF),
}

// Card timing, in seconds into the card's run (its entrance included).
const (
	titleDecryptAt  = 0.15
	titleDecryptFor = 0.9
	bodyTypeAt      = 0.8
	bodyTypePerRune = 0.012
)

// Card layout, as fractions of the card's height.
const (
	horizonAt = 0.8
	sunSize   = 0.2
)

// cardText is what one card says: a small kicker line, the title, and the
// summary beneath it.
type cardText struct {
	kicker, title, body string
}

// cardEpoch is the instant the first card's show starts. Each card starts an
// hour later than the last, so each seeds its own show: a different entrance,
// exit and glitches from its neighbours.
var cardEpoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func introCard(size image.Point, modes, dwell int, seq int) segment {
	return card(size, cardText{
		kicker: "CYBERHUD",
		title:  "DISPLAY MODE GALLERY",
		body:   fmt.Sprintf("%d display modes, each running at native resolution on a 240x240 color LCD.", modes),
	}, dwell, seq)
}

func modeCard(size image.Point, e entry, i, n, dwell int) segment {
	return card(size, cardText{
		kicker: fmt.Sprintf("%02d / %02d   %s", i+1, n, strings.ToUpper(e.def.Category)),
		title:  e.def.Title,
		body:   e.def.Summary,
	}, dwell, i+1)
}

// card is one title card's frames: its show resolved frame by frame from the
// start of its first run to the start of the next, then rendered on demand.
func card(size image.Point, ct cardText, dwell, seq int) segment {
	hints := textlayout.TextHints{
		PixelWidth:  size.X,
		PixelHeight: size.Y,
		Capability:  panelcap.ColorFast,
	}
	base := style.NewStyleContext(hints, style.NoDecor())
	scene := kit.Scene{
		ID: "card", Palette: cardPalette, Poster: 0.5,
		Draw: func(c *kit.Canvas) { drawCard(c, ct) },
		// One-pixel fringes: the panel-scaled default sits 4 px off text this
		// size and blurs it.
		FringeUnit: 1,
	}
	opts := kit.Opts{Animate: true, Dwell: dwell, Poster: 0.5}

	type moment struct {
		f   kit.Frame
		now time.Time
	}
	var a kit.Animator
	start := cardEpoch.Add(time.Duration(seq) * time.Hour)
	var show []moment
	for i := 0; i < 10*60*fps; i++ {
		now := start.Add(time.Duration(i) * frameInterval)
		f := a.Frame(now, opts)
		if f.Cycle > 0 {
			break
		}
		show = append(show, moment{f, now})
	}
	return segment{
		frames: len(show),
		render: func(i int) *image.RGBA {
			m := show[i]
			vd := kit.Stage(scene, m.f, base.WithFrameTime(m.now), kit.Effects{})
			return flatten(size, vd)
		},
	}
}

// flatten composites a view's sprites over black in depth order.
func flatten(size image.Point, vd style.ViewData) *image.RGBA {
	img := image.NewRGBA(image.Rectangle{Max: size})
	draw.Draw(img, img.Rect, image.Black, image.Point{}, draw.Src)
	sprites := append(vd.Sprites[:0:0], vd.Sprites...)
	sort.SliceStable(sprites, func(i, j int) bool { return sprites[i].Z < sprites[j].Z })
	for _, s := range sprites {
		if s.Image == nil {
			continue
		}
		b := s.Image.Bounds()
		draw.Draw(img, b.Sub(b.Min).Add(s.Place.Rect.Min), s.Image, b.Min, draw.Over)
	}
	return img
}

// drawCard paints a card: the horizon on the back layer, and the kicker, title,
// rule and summary on the glowing layer, as one block centered in the sky
// above the sun.
func drawCard(c *kit.Canvas, ct cardText) {
	hz := backdrop.Horizon(backdrop.HorizonConfig{
		Bounds:    c.Back.Rect,
		Horizon:   horizonAt,
		Grid:      kit.RGBA(0xFF2D95, 0x80),
		SunTop:    kit.RGBA(0xFFD860, 0x88),
		SunBottom: kit.RGBA(0xFF2D95, 0x88),
		SunSize:   sunSize,
		Speed:     0.8,
	}, c.At)
	if hz != nil {
		draw.Draw(c.Back, c.Back.Rect, hz.Image, image.Point{}, draw.Over)
	}

	u := max(1, c.H/100)
	kickT := kit.TypeAtMost(16 * u / 5)
	titleT := kit.TypeForCols(len([]rune(ct.title)), c.W*9/10, 64*u/5)
	bodyT := kit.TypeAtMost(24 * u / 5)
	lines := wrapWords(ct.body, colsFor(bodyT, c.W*8/10))

	gapKick, gapRule, ruleH, lead := 4*u, 5*u, max(2, u/2), 2*u
	blockH := kickT.H() + gapKick + titleT.H() + gapRule + ruleH + gapRule +
		len(lines)*bodyT.H() + max(0, len(lines)-1)*lead
	sky := int(float64(c.H) * (horizonAt - sunSize))
	y := max(2*u, (sky-blockH)/2)
	cx := c.W / 2

	kit.TextC(c.Fore, kickT, ct.kicker, cx, y, c.Pal.Accent)
	y += kickT.H() + gapKick

	titleP := texteffect.Progress((c.T - titleDecryptAt) / titleDecryptFor)
	kit.TextC(c.Fore, titleT, texteffect.Decrypt(ct.title, titleP, c.Seed), cx, y, c.Pal.Hi)
	y += titleT.H() + gapRule

	ruleW := titleT.Width(len([]rune(ct.title)))
	kit.Fill(c.Fore, image.Rect(cx-ruleW/2, y, cx+ruleW/2, y+ruleH), c.Pal.Accent)
	y += ruleH + gapRule

	// The summary types itself out across its lines, each line centered on
	// its full width so the text never shifts as it appears.
	total := 0
	for _, l := range lines {
		total += len([]rune(l))
	}
	typeFor := bodyTypePerRune * float64(total)
	shown := texteffect.RevealCount(total, texteffect.Progress((c.T-bodyTypeAt)/max(typeFor, 0.01)))
	for _, l := range lines {
		r := []rune(l)
		x := cx - bodyT.Width(len(r))/2
		k := min(shown, len(r))
		kit.Text(c.Fore, bodyT, string(r[:k]), x, y, c.Pal.Mid)
		shown -= k
		y += bodyT.H() + lead
	}
}

// colsFor is how many glyphs of t fit across width pixels.
func colsFor(t kit.Type, width int) int {
	if t.Adv() <= 0 || width < t.GlyphW() {
		return 1
	}
	return (width-t.GlyphW())/t.Adv() + 1
}

// wrapWords breaks s into lines of at most cols runes at spaces. A word longer
// than a line gets a line of its own.
func wrapWords(s string, cols int) []string {
	var lines []string
	var cur []rune
	for _, w := range strings.Fields(s) {
		wr := []rune(w)
		if len(cur) > 0 && len(cur)+1+len(wr) > cols {
			lines = append(lines, string(cur))
			cur = nil
		}
		if len(cur) > 0 {
			cur = append(cur, ' ')
		}
		cur = append(cur, wr...)
	}
	if len(cur) > 0 {
		lines = append(lines, string(cur))
	}
	return lines
}
