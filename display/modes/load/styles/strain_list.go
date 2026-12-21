package styles

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
	scolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
)

// loadPaddingPct keeps the whole composition off the panel edges (bezels).
const loadPaddingPct = 4

// lingerDim is the brightness of an item that has stopped straining and is
// about to leave, as a fraction of its color (grayscale and color panels; on
// 1-bit panels a dimmed glyph would vanish, so it stays full).
const lingerDim = 0.5

// strainListBuild is the shared engine. The eye lands at the centre of a
// display, so the centre holds what matters most:
//
//   - Under strain, the most severe item is the hero, dead centre and large:
//     its name ("what") on one line, its strains ("why") one tier smaller
//     beneath. The other items surround it, alternating below and above in
//     severity order, each ring out from the centre one font tier smaller,
//     each row centred as "name  why".
//   - On a healthy box (nothing straining) the centre holds the machine load,
//     large and calm, with a small "CPU" caption.
//
// A whole-machine load sparkline (the last source.HistoryWindow of readings,
// pulsing while the machine is in alarm) runs along the top edge as
// peripheral context. Text is sized to fit, never ellipsized: a ring row that does not
// fit its tier steps down, drops its "why" at the smallest tier (what comes
// first), and clips only its name as a last resort; rows that run out of
// room are dropped, and those are always the least severe. The view is
// rendered entirely in the pixel sprite plane; Text.Rows stays empty.
func strainListBuild(snap source.Snapshot, ctx style.StyleContext, p Params) style.ViewData {
	if !snap.OK {
		return modekit.Message(ctx, "(no data)")
	}

	bridge := ctx.Layout(loadPaddingPct)
	wOx, wOy := bridge.ContentOrigin()
	ox, oy := int(wOx), int(wOy) // world pixels
	w := bridge.AvailableContentWidth()
	h := bridge.AvailableContentHeight()
	if w < 1 || h < 1 {
		return modekit.Message(ctx, "(too small)")
	}
	isColor := isColorPanel(ctx)
	machineCol := loadColor(snap.Machine.Severity, isColor)
	tiers := distinctSizes(ctx)
	stripH := max(6, h/8) // the load sparkline band
	gap := max(2, h/60)
	if !canShowText(ctx, tiers, w, h-stripH-gap) {
		return barOnly(snap.Machine, machineCol, ctx, image.Rect(ox, oy, ox+w, oy+h))
	}
	c := composer{ctx: ctx, tiers: tiers, ox: ox, w: w, isColor: isColor}

	// Peripheral context: the machine load history along the top edge.
	if spark := sparkline(snap.Machine, image.Rect(ox, oy, ox+w, oy+stripH), ctx, isColor); spark != nil {
		c.vd.Sprites = append(c.vd.Sprites, *spark)
	}

	c.gap = gap
	c.top = oy + stripH + c.gap
	c.bottom = oy + h
	centerY := oy + h/2

	if len(snap.Items) == 0 {
		c.calm(snap.Machine, machineCol, centerY)
		return c.vd
	}
	c.strained(snap.Items, centerY)
	return c.vd
}

// textProbe is the shortest text the layout must be able to show whole for
// text to be worth drawing: one full core's strain.
const textProbe = "CPU 100%"

// canShowText reports whether the smallest font fits textProbe across width
// and one row within the text band's height.
func canShowText(ctx style.StyleContext, tiers []tiercatalog.Tier, width, bandH int) bool {
	if len(tiers) == 0 {
		return false
	}
	m := ctx.Metrics(tiers[0])
	return m.Fits(textProbe, width) && m.RowHeight() <= bandH
}

// barOnly is the layout for panels too small for text: the whole content
// area is the machine load bar, length the current load, color the sustained
// load. It fills bottom-to-top on panels taller than wide.
func barOnly(mach source.Machine, col color.RGBA, ctx style.StyleContext, bounds image.Rectangle) style.ViewData {
	orient := progressbar.OrientHorizontal
	if bounds.Dy() > bounds.Dx() {
		orient = progressbar.OrientVertical
	}
	var vd style.ViewData
	if bar := progressbar.Render(progressbar.Config{
		Style:       progressbar.Linear,
		Orientation: orient,
		Value:       mach.Busy,
		Bounds:      bounds,
		Foreground:  col,
		Background:  trackBG,
		Gradient:    loadShading(col, ctx),
	}); bar != nil {
		bar.Label = "machine-load"
		vd.Sprites = append(vd.Sprites, *bar)
	}
	return vd
}

// distinctSizes returns the catalog tiers, ascending, keeping only tiers whose
// resolved font differs in size from the next smaller kept one. Adjacent
// tiers can resolve to the same face on a given panel, so "one size smaller"
// must step through this list, not the raw tier order.
func distinctSizes(ctx style.StyleContext) []tiercatalog.Tier {
	var out []tiercatalog.Tier
	lastAdv, lastRow := -1, -1
	for _, t := range ctx.FontCatalog().Tiers() {
		m := ctx.Metrics(t)
		if !m.Usable() || (m.Advance() <= lastAdv && m.RowHeight() <= lastRow) {
			continue
		}
		out = append(out, t)
		lastAdv, lastRow = m.Advance(), m.RowHeight()
	}
	return out
}

// composer places centred text lines within the content area.
type composer struct {
	ctx         style.StyleContext
	tiers       []tiercatalog.Tier // distinct sizes, ascending
	ox, w       int
	top, bottom int // usable vertical band for text
	gap         int
	isColor     bool
	vd          style.ViewData
}

// fit returns the index of the largest tier at or below maxIdx whose font
// renders text within the content width and whose row is at most maxH tall,
// or -1 when none does.
func (c *composer) fit(text string, maxIdx, maxH int) int {
	for i := min(maxIdx, len(c.tiers)-1); i >= 0; i-- {
		m := c.ctx.Metrics(c.tiers[i])
		if m.Usable() && m.RowHeight() <= maxH && m.Fits(text, c.w) {
			return i
		}
	}
	return -1
}

// rowH is the row height of tier index i.
func (c *composer) rowH(i int) int { return c.ctx.Metrics(c.tiers[i]).RowHeight() }

// line draws text centred horizontally in the content area, at tier index i,
// with its row starting at y.
func (c *composer) line(text string, i, y int, col color.RGBA, label string) {
	if sp := textlabel.Render(textlabel.Config{
		Text:       text,
		Bounds:     image.Rect(c.ox, y, c.ox+c.w, y+c.rowH(i)),
		Font:       textsprite.Face(c.ctx.Catalog(), "", c.tiers[i]),
		Alignment:  textlabel.Center,
		Foreground: col,
	}); sp != nil {
		sp.Label = label
		c.vd.Sprites = append(c.vd.Sprites, *sp)
	}
}

// heroBlock centres a two-line block (big line over a smaller one) on
// centerY within the usable band and draws it. small < 0 omits the second
// line. Returns the block's top and bottom.
func (c *composer) heroBlock(bigText string, big int, smallText string, small int, col color.RGBA, centerY int, label string) (int, int) {
	blockH := c.rowH(big)
	if small >= 0 {
		blockH += c.rowH(small)
	}
	top := max(c.top, centerY-blockH/2)
	c.line(bigText, big, top, col, label+"-what")
	if small >= 0 {
		c.line(smallText, small, top+c.rowH(big), col, label+"-why")
	}
	return top, top + blockH
}

// calm is the healthy state: the machine load, large, in the centre.
func (c *composer) calm(mach source.Machine, col color.RGBA, centerY int) {
	pct := fmt.Sprintf("%d%%", int(mach.Busy*100+0.5))
	big := c.fit("100%", len(c.tiers)-1, (c.bottom-c.top)/2) // widest value, so size never jumps
	if big < 0 {
		big = 0
	}
	small := c.fit("CPU", big-2, c.rowH(big))
	c.heroBlock(pct, big, "CPU", small, col, centerY, "machine")
}

// strained lays out the hero (most severe item) in the centre and the rest in
// rings around it.
func (c *composer) strained(items []source.Item, centerY int) {
	hero := items[0]
	col := rowColor(hero, c.isColor, c.ctx)
	heroName := itemName(hero)
	big := c.fit(heroName, len(c.tiers)-1, (c.bottom-c.top)/3)
	if big < 0 {
		big = 0 // the hero is mandatory: smallest tier, name clipped below
	}
	name := nameLabel(c.ctx.Metrics(c.tiers[big]), hero, c.w)
	why := strainText(hero.Strains)
	small := c.fit(why, big-1, c.rowH(big))
	if small < 0 {
		// No smaller size fits (the panel is at its smallest face): the
		// hero's why still matters, so show it at the name's size.
		small = c.fit(why, big, c.rowH(big))
	}
	heroTop, heroBottom := c.heroBlock(name, big, why, small, col, centerY, "hero")

	above := heroTop - c.gap    // next row above ends here
	below := heroBottom + c.gap // next row below starts here
	rest := items[1:]
	ceiling := big - 1 // each ring is smaller than the one inside it
	for start := 0; start < len(rest); start += 2 {
		// A ring is the pair of items at the same distance from the hero
		// (one below, one above). Both share one size, the smaller of their
		// fits, so a less severe item never out-sizes a more severe one.
		ring := rest[start:min(start+2, len(rest))]
		tier := max(0, ceiling)
		for _, item := range ring {
			tier = min(tier, c.ringFit(item, ceiling))
		}
		for j, item := range ring {
			text := c.ringText(item, tier)
			if text == "" {
				return
			}
			rh := c.rowH(tier)
			preferBelow := j == 0
			fitsBelow := below+rh <= c.bottom
			fitsAbove := above-rh >= c.top
			label := "item-" + strconv.Itoa(start+j+1)
			switch {
			case (preferBelow || !fitsAbove) && fitsBelow:
				c.line(text, tier, below, rowColor(item, c.isColor, c.ctx), label)
				below += rh
			case fitsAbove:
				above -= rh
				c.line(text, tier, above, rowColor(item, c.isColor, c.ctx), label)
			default:
				return // no room either side: the rest are less severe still
			}
		}
		ceiling = tier - 1
	}
}

// ringFit is the largest size at or below maxIdx at which an item's full
// "name  why" fits the width, or the smallest size when none does.
func (c *composer) ringFit(item source.Item, maxIdx int) int {
	if i := c.fit(ringFull(item), max(0, maxIdx), c.bottom-c.top); i >= 0 {
		return i
	}
	return 0
}

// ringText is an item's row text at size i: "name  why" when it fits;
// otherwise the name alone (what before why), clipped if it must be.
func (c *composer) ringText(item source.Item, i int) string {
	m := c.ctx.Metrics(c.tiers[i])
	if full := ringFull(item); m.Fits(full, c.w) {
		return full
	}
	return nameLabel(m, item, c.w)
}

// ringFull is a ring row's complete text: what, then why.
func ringFull(item source.Item) string {
	return itemName(item) + "  " + strainText(item.Strains)
}

// itemName is the full "what": the command name, plus " xN" for N merged
// processes.
func itemName(item source.Item) string {
	if item.Count > 1 {
		return fmt.Sprintf("%s x%d", item.Name, item.Count)
	}
	return item.Name
}

// strainText renders an item's strains, e.g. "CPU 180%".
func strainText(strains []source.Strain) string {
	parts := make([]string, 0, len(strains))
	for _, s := range strains {
		switch s.Kind {
		case source.StrainCPU:
			parts = append(parts, fmt.Sprintf("CPU %d%%", int(s.Value*100+0.5)))
		}
	}
	return strings.Join(parts, " ")
}

// rowColor is an item's color: severity on the load ramp, dimmed while the
// item lingers after it stopped straining (not on 1-bit panels, where a
// dimmed glyph would vanish).
func rowColor(item source.Item, isColor bool, ctx style.StyleContext) color.RGBA {
	col := loadColor(item.Severity, isColor)
	if item.Lingering && ctx.Cap() >= style.GrayscaleSlow {
		col = scolor.Scale(col, lingerDim)
	}
	return col
}

// nameLabel fits an item's "what" to width in metrics m: the command name,
// plus " xN" when the item merges N processes. The count is part of the
// identity, so it survives clipping: the name is cut first, and only if not
// even one character of name fits beside the count is the count dropped and
// the bare name clipped.
func nameLabel(m layout.Metrics, item source.Item, width int) string {
	if item.Count > 1 {
		suffix := fmt.Sprintf(" x%d", item.Count)
		if name := m.ClipKeeping(item.Name, suffix, width); name != "" {
			return name + suffix
		}
	}
	return m.Clip(item.Name, width)
}
