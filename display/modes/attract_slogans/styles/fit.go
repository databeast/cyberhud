package styles

import (
	"image"
	"sort"
	"strings"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/fontpin"
	font "github.com/databeast/cyberhud/display/surface/fonts"
)

// Fitting a slogan to a panel. A slogan is set whole: word-wrapped at the
// largest size whose wrapped block fits the text box, never cut. When even the
// smallest face cannot hold it, it scrolls past as a marquee instead.

// families are the font families slogans are set in, in preference order on
// ties of size.
var families = []string{"spleen-", "terminus-"}

const (
	// defaultMaxScale caps how far the largest face is blown up for a short
	// slogan on a big panel.
	defaultMaxScale = 4
	// scaledHeightCap is the tallest a blown-up face may be, as a percentage of
	// the text box height, so a one-word slogan stays a headline, not a wall.
	scaledHeightCap = 42
	// minBrokenCols is the narrowest line a word may be broken across when no
	// face fits the slogan word-whole; narrower than this, it scrolls instead.
	minBrokenCols = 6
)

// candidate is one face at one whole-number scale.
type candidate struct {
	face  font.Face
	m     font.Metrics
	scale int
}

func (c candidate) adv() int    { return c.m.GlyphAdvance * c.scale }
func (c candidate) glyphW() int { return c.m.GlyphWidth * c.scale }
func (c candidate) cellH() int  { return c.m.GlyphHeight * c.scale }

// gap is the leading between wrapped lines.
func (c candidate) gap() int { return max(1, c.m.GlyphHeight/6) * c.scale }

// width is the pixel width of n glyphs.
func (c candidate) width(n int) int {
	if n <= 0 {
		return 0
	}
	return (n-1)*c.adv() + c.glyphW()
}

// cols is how many glyphs fit across px.
func (c candidate) cols(px int) int {
	if c.adv() <= 0 || px < c.glyphW() {
		return 0
	}
	return (px-c.glyphW())/c.adv() + 1
}

// blockH is the height of lines wrapped lines.
func (c candidate) blockH(lines int) int {
	if lines <= 0 {
		return 0
	}
	return lines*c.cellH() + (lines-1)*c.gap()
}

// nativeFaces is every face of the slogan families at its own size, tallest
// first, the preferred family first on ties.
func nativeFaces(ctx style.StyleContext) []candidate {
	var native []candidate
	for _, f := range fontpin.Families(ctx, "slogans are fitted from every size of their families", families...) {
		native = append(native, candidate{face: f, m: f.Metrics(), scale: 1})
	}
	sort.SliceStable(native, func(i, j int) bool {
		a, b := native[i], native[j]
		if a.m.GlyphHeight != b.m.GlyphHeight {
			return a.m.GlyphHeight > b.m.GlyphHeight
		}
		return familyRank(a.face.ID()) < familyRank(b.face.ID())
	})
	return native
}

func familyRank(id string) int {
	id = strings.ToLower(id)
	for i, f := range families {
		if strings.HasPrefix(id, f) {
			return i
		}
	}
	return -1
}

// candidates is every native face, plus the largest blown up 2x..maxScale,
// tallest first.
func candidates(base []candidate, maxScale int) []candidate {
	out := append([]candidate(nil), base...)
	if len(base) > 0 {
		for s := 2; s <= maxScale; s++ {
			c := base[0]
			c.scale = s
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].cellH() > out[j].cellH() })
	return out
}

// span is one wrapped line: a rune range [start, end) of the slogan.
type span struct{ start, end int }

func (s span) n() int { return s.end - s.start }

// setting is a slogan fitted to a box: the face, the wrapped lines, and
// whether the block is set flush left (a slogan with its own line breaks, a
// boot prompt, reads as typed text) or each line centered.
type setting struct {
	c     candidate
	lines []span
	left  bool
}

// widest is the longest line, in glyphs.
func (s setting) widest() int {
	w := 0
	for _, l := range s.lines {
		w = max(w, l.n())
	}
	return w
}

// fitText sets text in a box of the given size, at the largest candidate whose
// wrapped block fits. ok is false when nothing fits: the slogan scrolls.
func fitText(base []candidate, text string, box image.Point, maxScale int) (setting, bool) {
	runes := []rune(text)
	left := strings.ContainsRune(text, '\n')
	for _, c := range candidates(base, maxScale) {
		if c.scale > 1 && c.cellH()*100 > box.Y*scaledHeightCap {
			continue
		}
		lines, ok := wrap(runes, c.cols(box.X), false)
		if ok && c.blockH(len(lines)) <= box.Y {
			return setting{c: c, lines: lines, left: left}, true
		}
	}
	// Last resort before scrolling: the smallest face, breaking words that are
	// wider than a line.
	if len(base) == 0 {
		return setting{}, false
	}
	small := base[len(base)-1]
	if cols := small.cols(box.X); cols >= minBrokenCols {
		lines, _ := wrap(runes, cols, true)
		if small.blockH(len(lines)) <= box.Y {
			return setting{c: small, lines: lines, left: left}, true
		}
	}
	return setting{}, false
}

// marqueeFace is the face a scrolling slogan is set in: the tallest native face
// no taller than h, or the smallest when none is (it is cropped to the panel).
func marqueeFace(base []candidate, h int) candidate {
	for _, c := range base {
		if c.cellH() <= h {
			return c
		}
	}
	return base[len(base)-1]
}

// wrap breaks runes into lines of at most cols glyphs, at spaces and at the
// slogan's own line breaks. The space a line breaks at belongs to neither line.
// A word longer than cols fails the wrap, unless hard is set, which breaks it.
func wrap(runes []rune, cols int, hard bool) ([]span, bool) {
	if cols < 1 {
		return nil, false
	}
	var out []span
	for ps := 0; ps <= len(runes); {
		pe := ps
		for pe < len(runes) && runes[pe] != '\n' {
			pe++
		}
		i := ps
		for i < pe {
			for i < pe && runes[i] == ' ' {
				i++
			}
			if i >= pe {
				break
			}
			start, brk, j := i, -1, i
			for j < pe && j-start < cols {
				if runes[j] == ' ' {
					brk = j
				}
				j++
			}
			switch {
			case j >= pe:
				out = append(out, span{start, pe})
				i = pe
			case runes[j] == ' ':
				out = append(out, span{start, j})
				i = j
			case brk > start:
				out = append(out, span{start, brk})
				i = brk
			case hard:
				out = append(out, span{start, j})
				i = j
			default:
				return nil, false
			}
		}
		ps = pe + 1
	}
	return out, len(out) > 0
}
