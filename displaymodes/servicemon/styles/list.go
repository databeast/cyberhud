package styles

import (
	"image"
	"image/color"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/greeble"
	"github.com/databeast/cyberhud/display/widgets/led"
	"github.com/databeast/cyberhud/display/widgets/sweep"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// listPaddingPct is the inset the list lays out against. Zero: the list is a
// glanceable block and every pixel of a small panel is spent on it.
const listPaddingPct = 0

// listCeiling is the largest face the list uses: the region's normal one.
const listCeiling = tiercatalog.TierNormal

// wantRows is how many ports a page should show at least, when there are that
// many: a bigger face that shows fewer loses to a smaller that shows these. A
// list of fewer ports wants all of them.
const wantRows = 3

// minFooterRows is how few rows a page can have and still give one to the page
// counter. Below it the pages turn with no counter.
const minFooterRows = 3

// tinyPanel is the shorter-side size below which the brackets are dropped:
// there is no room for decoration around the content.
const tinyPanel = 48

// column is one cell of a port's row.
type column int

const (
	colPort column = iota
	colNum
	colName
)

// forms are the column sets a row can take, richest first. A narrow panel
// takes the first the width allows; the port is always there, without its
// protocol in the last form. The LED ahead of each row says up or down, so no
// column does. The name column is left out of a form when no row has a name.
var forms = [][]column{
	{colPort, colName},
	{colPort},
	{colNum},
}

// The colors a panel with levels or hues uses. A 1-bit panel draws everything
// white: a color may land either side of its on threshold, and the mark and
// the state word already tell a port that is up from one that is down.
var (
	white     = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	gray      = color.RGBA{0x90, 0x90, 0x90, 0xFF}
	upGreen   = color.RGBA{0x30, 0xC0, 0x50, 0xFF}
	upFlash   = color.RGBA{0x90, 0xFF, 0xA8, 0xFF}
	downRed   = color.RGBA{0xE0, 0x40, 0x40, 0xFF}
	downFlash = color.RGBA{0xFF, 0x90, 0x90, 0xFF}
)

// plan is a solved layout: the columns and their widths, the face, and how the
// list pages.
type plan struct {
	cols    []column
	widths  []int // characters of each column
	gutter  int   // blank characters ahead of each row, where its LED sits
	chars   int   // characters of a row, with the gutter and the gaps between columns
	m       layout.Metrics
	perPage int  // ports on a page
	pages   int  // pages the list takes
	footer  bool // the last row of a page is the page counter
}

// listBuild is the adaptive engine every servicemon style drives. It places
// the resolved view: one row per port with its cells in columns, the page the
// mode chose, and a page counter under a list that takes more than one.
//
// It picks the widest column set that fits the panel, each at the largest
// face, up to the region's normal one, that fits the width and shows at least
// wantRows ports. Text is never cut and never ellipsized: a column that does
// not fit is left out.
func listBuild(v source.View, ctx style.StyleContext, p Params) style.ViewData {
	bridge := ctx.Layout(listPaddingPct)
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		vd := style.ViewData{}
		modekit.GuardEmptyItems(&vd)
		return vd
	}
	if len(v.Rows) == 0 {
		return emptyBuild(v, ctx, p)
	}
	pl := solve(v, ctx, p)
	page := min(max(v.Page, 0), pl.pages-1)
	first := page * pl.perPage
	shown := v.Rows[first:min(len(v.Rows), first+pl.perPage)]

	specs := make([]style.RowSpec, 0, pl.perPage+1)
	for _, r := range shown {
		specs = append(specs, style.RowSpec{
			Text:       rowText(r, pl),
			Font:       pl.m,
			Color:      rowColor(ctx, r),
			Fade:       max(r.Fade, v.PageFade),
			MeasureLen: pl.chars,
		})
	}
	if pl.footer {
		// Blank rows keep the counter at the same place on a short last page.
		for len(specs) < pl.perPage {
			specs = append(specs, style.RowSpec{Font: pl.m, MeasureLen: pl.chars})
		}
		specs = append(specs, style.RowSpec{
			Text:       padLeft(source.PageFooter(page, pl.pages), pl.chars),
			Font:       pl.m,
			Color:      dimColor(ctx),
			Fade:       v.PageFade,
			MeasureLen: pl.chars,
		})
	}
	block := ctx.LayoutRows(listPaddingPct, specs)
	x := bridge.CenterX(pl.chars, pl.m)
	block.AlignLeft(x)
	vd := style.ViewData{Text: block}
	vd.Sprites = append(vd.Sprites, leds(ctx, bridge, block, pl, x, shown, v.PageFade)...)
	vd.Sprites = append(vd.Sprites, sweeps(ctx, bridge, block, pl, x, shown)...)
	return finish(vd, v, ctx, p)
}

// finish adds the corner brackets, under the text, and guards a view with no
// rows.
func finish(vd style.ViewData, v source.View, ctx style.StyleContext, p Params) style.ViewData {
	h := ctx.Hints()
	if v.Brackets && !p.NoChrome && min(h.PixelWidth, h.PixelHeight) >= tinyPanel {
		vd.Sprites = append(brackets(ctx, v.Accent.RGBA()), vd.Sprites...)
	}
	modekit.GuardEmptyItems(&vd)
	return vd
}

// solve picks the form, face and paging for v on the panel of ctx.
func solve(v source.View, ctx style.StyleContext, p Params) plan {
	bridge := ctx.Layout(listPaddingPct)
	w, h := bridge.AvailableContentWidth(), bridge.AvailableContentHeight()
	n := len(v.Rows)
	if n == 0 || w <= 0 || h <= 0 {
		return plan{perPage: n, pages: 1}
	}
	ceiling := p.MaxTier
	if ceiling == "" {
		ceiling = listCeiling
	}
	tiers := modekit.TiersDown(ctx, ceiling)
	want := min(n, wantRows)
	for _, form := range forms {
		cols, widths, body := measure(v.Rows, form)
		for _, t := range tiers {
			m := ctx.Metrics(t)
			if !m.Usable() {
				continue
			}
			g := gutterFor(m)
			if !m.Fits(strings.Repeat("M", g+body), w) {
				continue
			}
			if pl := paginate(bridge, cols, widths, g+body, m, n, h); pl.perPage >= want {
				pl.gutter = g
				return pl
			}
		}
	}
	// Nothing shows enough ports: the LED and port number alone in the smallest
	// face, which clips an overlong row at the edge rather than drop a port.
	cols, widths, body := measure(v.Rows, forms[len(forms)-1])
	m := ctx.Metrics(tiers[len(tiers)-1])
	g := 0
	if m.Usable() {
		g = gutterFor(m)
	}
	pl := paginate(bridge, cols, widths, g+body, m, n, h)
	pl.gutter = g
	return pl
}

// ledSize is the diameter of a row's LED in face m: a little over half the row.
func ledSize(m layout.Metrics) int { return min(max(m.RowHeight()*6/10, 3), 64) }

// ledGap is the space between a row's LED and its text.
func ledGap(d int) int { return max(2, d/3) }

// gutterFor is how many blank characters of face m hold a row's LED and the gap
// after it.
func gutterFor(m layout.Metrics) int {
	d := ledSize(m)
	return (d + ledGap(d) + m.Advance() - 1) / m.Advance()
}

// paginate is the paging of n ports in face m: all on one page when they fit,
// else pages that give their last row to a page counter when the page has rows
// to spare.
func paginate(bridge layout.LayoutCalculator, cols []column, widths []int, chars int, m layout.Metrics, n, h int) plan {
	pl := plan{cols: cols, widths: widths, chars: chars, m: m, perPage: 1, pages: 1}
	if !m.Usable() {
		return pl
	}
	probe := make([]layout.RowInput, h/m.RowHeight()+1)
	for i := range probe {
		probe[i] = layout.RowInput{TextLen: chars, Font: m}
	}
	rows := max(bridge.LayoutRows(probe).VisibleCount, 1)
	switch {
	case n <= rows:
		pl.perPage = n
	case rows >= minFooterRows:
		pl.perPage, pl.footer = rows-1, true
	default:
		pl.perPage = rows
	}
	pl.pages = (n + pl.perPage - 1) / pl.perPage
	return pl
}

// measure is the columns of form that some row has text in, the width in
// characters of each, and the width of a whole row, which has one space
// between columns.
func measure(rows []source.Row, form []column) ([]column, []int, int) {
	var cols []column
	var widths []int
	for _, c := range form {
		w := 0
		for _, r := range rows {
			w = max(w, len([]rune(cell(r, c))))
		}
		if w > 0 {
			cols = append(cols, c)
			widths = append(widths, w)
		}
	}
	total := max(len(cols)-1, 0)
	for _, w := range widths {
		total += w
	}
	return cols, widths, total
}

// cell is a row's text in column c.
func cell(r source.Row, c column) string {
	switch c {
	case colPort:
		return r.Port
	case colNum:
		return r.Num
	default:
		return r.Name
	}
}

// rowText is a port's cells padded into its columns: port numbers line up on
// the right, names and states on the left.
func rowText(r source.Row, pl plan) string {
	parts := make([]string, len(pl.cols))
	for i, c := range pl.cols {
		if c == colPort || c == colNum {
			parts[i] = padLeft(cell(r, c), pl.widths[i])
		} else {
			parts[i] = padRight(cell(r, c), pl.widths[i])
		}
	}
	return strings.Repeat(" ", pl.gutter) + strings.Join(parts, " ")
}

func padLeft(s string, width int) string {
	if n := width - len([]rune(s)); n > 0 {
		return strings.Repeat(" ", n) + s
	}
	return s
}

func padRight(s string, width int) string {
	if n := width - len([]rune(s)); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}

// rowColor is a port's color: green when it is up and red when it is down,
// brighter while it flashes a change. A 1-bit panel gets white always.
func rowColor(ctx style.StyleContext, r source.Row) color.Color {
	if mono(ctx) {
		return white
	}
	switch {
	case r.Tint == source.TintUp:
		return upFlash
	case r.Tint == source.TintDown:
		return downFlash
	case r.Up:
		return upGreen
	}
	return downRed
}

// dimColor is the color of the page counter and the empty message: gray where
// the panel has levels, white where gray would vanish.
func dimColor(ctx style.StyleContext) color.Color {
	if mono(ctx) {
		return white
	}
	return gray
}

// mono reports whether the panel is 1-bit, where gray text vanishes.
func mono(ctx style.StyleContext) bool {
	return texteffect.FadeStyleFor(ctx.Cap()) == texteffect.Dissolve
}

// frameTime is the instant decoration animates at: the frame time on a fast
// panel, the zero time (settled) on a slow one.
func frameTime(ctx style.StyleContext) time.Time {
	if !ctx.Cap().Fast() {
		return time.Time{}
	}
	return ctx.FrameTime()
}

// colored reports whether the panel has hue, where a port that is down can be
// a red LED. Elsewhere it is a ring against a filled LED, which a gray level
// or a 1-bit pixel can tell apart.
func colored(ctx style.StyleContext) bool { return ctx.Cap().Depth() == panelcap.DepthColor }

// leds is the LED ahead of each shown row, filled when the port is up and, on
// a panel without hue, a ring when it is down. It sits in the gutter, centered
// on the row's band, and fades with the row.
func leds(ctx style.StyleContext, bridge layout.LayoutCalculator, block style.TextBlock, pl plan, x layout.TTYX, shown []source.Row, pageFade texteffect.Fade) []widgets.Sprite {
	var out []widgets.Sprite
	origin := bridge.TTYToPixel(x, block.OffsetY)
	d := ledSize(pl.m)
	lx := origin.X + max((pl.gutter*pl.m.Advance()-ledGap(d)-d)/2, 0)
	y := origin.Y
	for i, r := range block.Rows {
		if i < len(shown) {
			row := shown[i]
			at := image.Pt(lx, y+max((r.Height-d)/2, 0))
			if s := led.Render(ledConfig(ctx, row, d, at)); s != nil {
				texteffect.Apply(s.Image, s.Place.Rect.Min, max(row.Fade, pageFade), texteffect.FadeStyleFor(ctx.Cap()))
				out = append(out, *s)
			}
		}
		y += r.Height + block.Spacing
	}
	return out
}

// ledConfig is the LED of a row of d pixels with its body at at.
func ledConfig(ctx style.StyleContext, r source.Row, d int, at image.Point) led.Config {
	cfg := led.Config{
		Diameter:   d,
		Bounds:     image.Rectangle{Min: at, Max: at.Add(image.Pt(d, d))},
		Brightness: -1.0, // the discrete State, not a brightness
		State:      led.On,
		Foreground: white,
	}
	// A glow is translucent, which a 1-bit panel cannot draw; a ring is unlit and
	// has none to give.
	glow := !mono(ctx)
	if !colored(ctx) {
		if !r.Up {
			cfg.State, cfg.BorderWidth, cfg.BorderColor = led.Off, 1, white
		}
		cfg.GlowEnabled = glow && r.Up
		cfg.GlowRadius = glowRadius(d, r)
		return cfg
	}
	switch {
	case r.Tint == source.TintUp:
		cfg.Foreground = upFlash
	case r.Tint == source.TintDown:
		cfg.Foreground = downFlash
	case r.Up:
		cfg.Foreground = upGreen
	default:
		cfg.Foreground = downRed
	}
	cfg.GlowEnabled = glow
	cfg.GlowRadius = glowRadius(d, r)
	return cfg
}

// glowRadius is how far a lit LED of d pixels glows past its body: a quarter of
// its diameter, a third while its row flashes a change.
func glowRadius(d int, r source.Row) int {
	if r.Tint != source.TintNone {
		return max(2, d/3)
	}
	return max(1, d/4)
}

// sweeps is the scanline pass over each shown row that just changed state,
// drawn over the text in the row's new color and sized to the text block.
func sweeps(ctx style.StyleContext, bridge layout.LayoutCalculator, block style.TextBlock, pl plan, x layout.TTYX, shown []source.Row) []widgets.Sprite {
	var out []widgets.Sprite
	origin := bridge.TTYToPixel(x, block.OffsetY)
	width := pl.chars * pl.m.Advance()
	y := origin.Y
	for i, r := range block.Rows {
		if i < len(shown) && shown[i].Sweep > 0 {
			band := image.Rect(origin.X, y, origin.X+width, y+r.Height)
			c := sweepColor(ctx, shown[i])
			if s := sweep.Scanline(sweep.ScanlineConfig{
				Bounds:    band,
				Direction: sweep.Right,
				Thickness: 2,
				Trail:     band.Dx() / 3,
				Color:     c,
				Dissolve:  mono(ctx),
			}, shown[i].Sweep); s != nil {
				out = append(out, *s)
			}
		}
		y += r.Height + block.Spacing
	}
	return out
}

// sweepColor is the color of a row's scanline: that of the state it entered.
func sweepColor(ctx style.StyleContext, r source.Row) color.RGBA {
	switch {
	case mono(ctx):
		return white
	case r.Up:
		return color.RGBA{0x90, 0xFF, 0xA8, 0xA0}
	}
	return color.RGBA{0xFF, 0x90, 0x90, 0xA0}
}

// brackets is the corner brackets framing the panel, in a dimmed accent,
// breathing slowly.
func brackets(ctx style.StyleContext, accent color.RGBA) []widgets.Sprite {
	h := ctx.Hints()
	dim := color.RGBA{accent.R / 4 * 3, accent.G / 4 * 3, accent.B / 4 * 3, 0xFF}
	if mono(ctx) {
		dim = white // a dimmed color may fall below a 1-bit panel's on threshold
	}
	b := greeble.Brackets(greeble.BracketsConfig{
		Bounds:    image.Rect(0, 0, h.PixelWidth, h.PixelHeight),
		Inset:     max(2, h.PixelWidth/60),
		Thickness: max(1, h.PixelWidth/120),
		Color:     dim,
		Breathe:   4 * time.Second,
	}, frameTime(ctx))
	if b == nil {
		return nil
	}
	return []widgets.Sprite{*b}
}

// emptyBuild is the view of a list with no ports: the first wording that fits
// the width, centered. The last wording is shown whole in the smallest face
// when none fits.
func emptyBuild(v source.View, ctx style.StyleContext, p Params) style.ViewData {
	w := ctx.Layout(listPaddingPct).AvailableContentWidth()
	ceiling := p.MaxTier
	if ceiling == "" {
		ceiling = listCeiling
	}
	var text string
	var tier tiercatalog.Tier
	for i, t := range v.Empty {
		text = t
		if fit, ok := ctx.FitTier(t, w, ceiling); ok {
			tier = fit
			break
		}
		if i == len(v.Empty)-1 {
			tier = ctx.FitTierOrSmallest(t, w, ceiling)
		}
	}
	vd := style.ViewData{}
	if text != "" {
		vd.Text = ctx.LayoutRows(listPaddingPct, []style.RowSpec{{Text: text, Font: ctx.Metrics(tier), Color: dimColor(ctx)}})
	}
	return finish(vd, v, ctx, p)
}
