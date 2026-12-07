package styles

import (
	"image"
	"image/color"
	"strings"

	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
)

// qrPaddingPct is the inset the engine lays out against. The code carries its
// own quiet zone, so the panel edge is the only margin it needs.
const qrPaddingPct = 0

// defaultQuiet is the QR specification's quiet zone, in modules.
const defaultQuiet = 4

// narrowQuiet is the quiet zone used when the full one cannot fit. Phone
// scanners read it, though less forgivingly.
const narrowQuiet = 2

// plan is one way to lay the code and its label on the panel.
type plan struct {
	form    Form
	scale   int // pixels per module
	quiet   int // quiet zone, modules
	qrPx    int // side of the code image including its quiet zone
	lines   []string
	tier    tiercatalog.Tier
	metrics layout.Metrics
	textW   int // widest label line, pixels
	gap     int // between code and label, pixels
}

func (p plan) labelH() int { return len(p.lines) * p.metrics.RowHeight() }

// better reports whether p is a better plan than q: a larger code first, then
// a larger label font.
func (p plan) better(q plan) bool {
	if p.scale != q.scale {
		return p.scale > q.scale
	}
	return p.metrics.RowHeight() > q.metrics.RowHeight()
}

// qrBuild is the shared engine. It draws the code as large as the panel allows
// at a whole number of pixels per module, so every module is a crisp square,
// and fits the label beside or beneath it at the largest font that leaves the
// code no smaller. It never truncates the label: a label too wide for a line
// wraps at spaces. When no labelled layout fits, the code is drawn alone.
func qrBuild(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, p Params) style.ViewData {
	bridge := ctx.Layout(qrPaddingPct)
	w, h := bridge.AvailableContentWidth(), bridge.AvailableContentHeight()
	if w <= 0 || h <= 0 {
		return style.ViewData{Items: []string{"(too small)"}}
	}
	if len(snap.Notice) > 0 {
		return noticeView(snap.Notice, ctx, bridge, p)
	}

	label := string(snap.Label)
	n := snap.Matrix.N
	ceiling := p.MaxLabelTier
	if ceiling == "" {
		ceiling = tiercatalog.TierLarge
	}
	quiets := []int{p.Quiet, narrowQuiet}
	if p.Quiet <= 0 {
		quiets[0] = defaultQuiet
	}

	var best plan
	found := false
	for _, q := range quiets {
		for _, form := range []Form{FormStacked, FormSide} {
			if p.Form != FormAuto && p.Form != form {
				continue
			}
			var c plan
			var ok bool
			if form == FormStacked {
				c, ok = planStacked(ctx, label, n, q, w, h, ceiling)
			} else {
				c, ok = planSide(ctx, label, n, q, w, h, ceiling)
			}
			if ok && (!found || c.better(best)) {
				best, found = c, true
			}
		}
		if found {
			break
		}
	}
	if !found {
		// A forced form that cannot fit falls back to the other.
		if p.Form != FormAuto {
			p.Form = FormAuto
			return qrBuild(snap, pol, ctx, p)
		}
		return codeOnlyView(snap, ctx, bridge, quiets)
	}
	return labelledView(snap, best, bridge, w, h)
}

// planStacked fits the label beneath the code. It tries each label font from
// the ceiling down and keeps the one that leaves the code largest.
func planStacked(ctx style.StyleContext, label string, n, quiet, w, h int, ceiling tiercatalog.Tier) (plan, bool) {
	var best plan
	found := false
	for _, tier := range tiersFrom(ctx, ceiling) {
		m := ctx.Metrics(tier)
		if !m.Usable() {
			continue
		}
		lines, textW, ok := wrap(label, m, w)
		if !ok {
			continue
		}
		gap := max(1, m.RowHeight()/4)
		avail := h - len(lines)*m.RowHeight() - gap
		scale := min(w, avail) / (n + 2*quiet)
		if scale < 1 {
			continue
		}
		c := plan{form: FormStacked, scale: scale, quiet: quiet, qrPx: (n + 2*quiet) * scale,
			lines: lines, tier: tier, metrics: m, textW: textW, gap: gap}
		if !found || c.better(best) {
			best, found = c, true
		}
	}
	return best, found
}

// planSide fits the label beside the code. For each label font it takes the
// largest code whose remaining width holds the label.
func planSide(ctx style.StyleContext, label string, n, quiet, w, h int, ceiling tiercatalog.Tier) (plan, bool) {
	var best plan
	found := false
	cells := n + 2*quiet
	for _, tier := range tiersFrom(ctx, ceiling) {
		m := ctx.Metrics(tier)
		if !m.Usable() {
			continue
		}
		gap := max(2, m.Advance())
		for scale := min(h, w) / cells; scale >= 1; scale-- {
			qrPx := cells * scale
			lines, textW, ok := wrap(label, m, w-qrPx-gap)
			if !ok || len(lines)*m.RowHeight() > h {
				continue
			}
			c := plan{form: FormSide, scale: scale, quiet: quiet, qrPx: qrPx,
				lines: lines, tier: tier, metrics: m, textW: textW, gap: gap}
			if !found || c.better(best) {
				best, found = c, true
			}
			break // a smaller code only shrinks the code for the same font
		}
	}
	return best, found
}

// tiersFrom lists the catalog's tiers from ceiling down to the smallest.
func tiersFrom(ctx style.StyleContext, ceiling tiercatalog.Tier) []tiercatalog.Tier {
	all := ctx.FontCatalog().Tiers() // ascending
	ceil := tiercatalog.NormalizeTier(ceiling)
	var out []tiercatalog.Tier
	started := false
	for i := len(all) - 1; i >= 0; i-- {
		if !started && all[i] != ceil {
			continue
		}
		started = true
		out = append(out, all[i])
	}
	return out
}

// wrap breaks text at spaces into lines that each fit width pixels in font m.
// ok is false when a single word is wider than the width, because the label
// is never cut mid-word.
func wrap(text string, m layout.Metrics, width int) (lines []string, widest int, ok bool) {
	if width <= 0 {
		return nil, 0, false
	}
	cur := ""
	flush := func() {
		if cur != "" {
			lines = append(lines, cur)
			widest = max(widest, m.TextWidth(cur))
		}
	}
	for _, word := range strings.Fields(text) {
		if !m.Fits(word, width) {
			return nil, 0, false
		}
		next := word
		if cur != "" {
			next = cur + " " + word
		}
		if cur != "" && !m.Fits(next, width) {
			flush()
			cur = word
			continue
		}
		cur = next
	}
	flush()
	return lines, widest, len(lines) > 0
}

// labelledView places a chosen plan: the code sprite and the label rows.
func labelledView(snap source.Snapshot, c plan, bridge layout.LayoutCalculator, w, h int) style.ViewData {
	ox, oy := bridge.ContentOrigin()

	var qrAt image.Point
	var labelTop int
	var lineX []layout.TTYX
	switch c.form {
	case FormSide:
		groupW := c.qrPx + c.gap + c.textW
		x0 := ox + (w-groupW)/2
		qrAt = image.Pt(x0, oy+(h-c.qrPx)/2)
		labelTop = oy + max(0, (h-c.labelH())/2)
		for _, l := range c.lines {
			off := x0 + c.qrPx + c.gap + (c.textW-c.metrics.TextWidth(l))/2
			lineX = append(lineX, layout.TTYX(off-ox))
		}
	default:
		total := c.qrPx + c.gap + c.labelH()
		top := oy + (h-total)/2
		qrAt = image.Pt(ox+(w-c.qrPx)/2, top)
		labelTop = top + c.qrPx + c.gap
		for _, l := range c.lines {
			off := (w - c.metrics.TextWidth(l)) / 2
			lineX = append(lineX, layout.TTYX(off))
		}
	}

	inputs := make([]layout.RowInput, len(c.lines))
	tiers := make([]tiercatalog.Tier, len(c.lines))
	for i, l := range c.lines {
		inputs[i] = layout.RowInput{TextLen: len([]rune(l)), Font: c.metrics}
		tiers[i] = c.tier
	}
	rows := bridge.LayoutRows(inputs)

	return style.ViewData{
		Items:        c.lines,
		Tiers:        tiers,
		LineOffsets:  lineX,
		OffsetY:      layout.TTYY(labelTop - oy),
		RowHeights:   rows.RowHeights,
		Spacing:      0,
		VisibleCount: len(c.lines),
		PaddingPct:   qrPaddingPct,
		Sprites:      []widgets.Sprite{codeSprite(snap.Matrix, c.quiet, c.scale, qrAt)},
	}
}

// codeOnlyView draws the code alone, as large as the panel allows, for a panel
// too small to hold the label as well.
func codeOnlyView(snap source.Snapshot, ctx style.StyleContext, bridge layout.LayoutCalculator, quiets []int) style.ViewData {
	w, h := bridge.AvailableContentWidth(), bridge.AvailableContentHeight()
	ox, oy := bridge.ContentOrigin()
	for _, q := range quiets {
		cells := snap.Matrix.N + 2*q
		scale := min(w, h) / cells
		if scale < 1 {
			continue
		}
		px := cells * scale
		vd := style.ViewData{
			PaddingPct: qrPaddingPct,
			Sprites: []widgets.Sprite{codeSprite(snap.Matrix, q, scale,
				image.Pt(ox+(w-px)/2, oy+(h-px)/2))},
		}
		style.GuardEmptyItems(&vd)
		return vd
	}
	return style.ViewData{Items: []string{"(too small)"}}
}

// noticeView shows text in place of a code: nothing configured, or the code
// could not be built. Rows are centred, each at the largest font that fits.
func noticeView(rows []string, ctx style.StyleContext, bridge layout.LayoutCalculator, p Params) style.ViewData {
	ceiling := p.MaxLabelTier
	if ceiling == "" {
		ceiling = tiercatalog.TierLarge
	}
	w := bridge.AvailableContentWidth()
	tier := ceiling
	for _, r := range rows {
		tier = smaller(ctx, tier, ctx.FitTierOrSmallest(r, w, ceiling))
	}
	m := ctx.Metrics(tier)
	inputs := make([]layout.RowInput, len(rows))
	tiers := make([]tiercatalog.Tier, len(rows))
	for i, r := range rows {
		inputs[i] = layout.RowInput{TextLen: len([]rune(r)), Font: m}
		tiers[i] = tier
	}
	res := bridge.LayoutRows(inputs)
	return style.ViewData{
		Items:        rows,
		Tiers:        tiers,
		LineOffsets:  res.Offsets,
		OffsetY:      res.OffsetY,
		RowHeights:   res.RowHeights,
		Spacing:      res.Spacing,
		VisibleCount: res.VisibleCount,
		PaddingPct:   qrPaddingPct,
	}
}

// smaller returns whichever of a and b is the smaller font in the catalog.
func smaller(ctx style.StyleContext, a, b tiercatalog.Tier) tiercatalog.Tier {
	for _, t := range ctx.FontCatalog().Tiers() { // ascending
		if t == a || t == b {
			return t
		}
	}
	return a
}

// codeSprite renders the matrix as a 1:1 sprite: scale pixels per module, a
// white quiet zone, dark modules black. It is black on white on every panel
// because that is what a phone scanner reads, whatever the panel's own theme.
func codeSprite(m source.Matrix, quiet, scale int, at image.Point) widgets.Sprite {
	side := (m.N + 2*quiet) * scale
	img := image.NewGray(image.Rect(0, 0, side, side))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	for y := 0; y < m.N; y++ {
		for x := 0; x < m.N; x++ {
			if !m.Dark(x, y) {
				continue
			}
			px, py := (x+quiet)*scale, (y+quiet)*scale
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.SetGray(px+dx, py+dy, color.Gray{Y: 0})
				}
			}
		}
	}
	return widgets.Sprite{Image: img, Position: at, Label: "qrcode"}
}
