package styles

import (
	"image/color"
	"strings"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/displaymodes/users/source"
)

// listPaddingPct is the inset the list lays out against. Zero: the list is a
// glanceable block and every pixel of a small panel is spent on it.
const listPaddingPct = 0

// listCeiling is the largest face the list uses: the region's normal one.
const listCeiling = tiercatalog.TierNormal

// wantRows is how many sessions a page should show at least, when there are
// that many: a bigger face that shows fewer loses to a smaller that shows
// these. A list of fewer sessions wants all of them.
const wantRows = 3

// minFooterRows is how few rows a page can have and still give one to the page
// counter. Below it the pages turn with no counter.
const minFooterRows = 3

// column is one cell of a session's row.
type column int

const (
	colUser column = iota
	colFrom
	colIdle
	colAge
)

// forms are the column sets a row can take, richest first. A narrow panel
// takes the first the width allows; the user is always there.
var forms = [][]column{
	{colUser, colFrom, colIdle, colAge},
	{colUser, colFrom, colIdle},
	{colUser, colFrom},
	{colUser},
}

// The colors a panel with levels or hues uses. A 1-bit panel draws everything
// white: a color may land either side of its on threshold, and the From cell
// already tells a local session (its terminal) from a remote one (its host).
var (
	white     = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	localGray = color.RGBA{0x90, 0x90, 0x90, 0xFF}
	loginGrn  = color.RGBA{0x40, 0xE0, 0x60, 0xFF}
	logoutRed = color.RGBA{0xFF, 0x50, 0x50, 0xFF}
)

// plan is a solved layout: the columns and their widths, the face, and how the
// list pages.
type plan struct {
	cols    []column
	widths  []int // characters of each column
	chars   int   // characters of a row, with the gaps between columns
	m       layout.Metrics
	perPage int  // sessions on a page
	pages   int  // pages the list takes
	footer  bool // the last row of a page is the page counter
}

// listBuild is the adaptive engine every users style drives. It places the
// resolved view: one row per session with its cells in columns, the page the
// mode chose, and a page counter under a list that takes more than one.
//
// It picks the widest column set that fits the panel (user, from, idle, age,
// then fewer), each at the largest face, up to the region's normal one, that
// fits the width and shows at least wantRows sessions. Text is never cut and
// never ellipsized: a column that does not fit is left out.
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
	block.AlignLeft(bridge.CenterX(pl.chars, pl.m))
	vd := style.ViewData{Text: block}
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
	for _, cols := range forms {
		widths, chars := measure(v.Rows, cols)
		probe := strings.Repeat("M", chars)
		for _, t := range tiers {
			m := ctx.Metrics(t)
			if !m.Usable() || !m.Fits(probe, w) {
				continue
			}
			if pl := paginate(bridge, cols, widths, chars, m, n, h); pl.perPage >= want {
				return pl
			}
		}
	}
	// Nothing shows enough sessions: the user alone in the smallest face, which
	// clips an overlong name at the edge rather than drop it.
	cols := forms[len(forms)-1]
	widths, chars := measure(v.Rows, cols)
	m := ctx.Metrics(tiers[len(tiers)-1])
	return paginate(bridge, cols, widths, chars, m, n, h)
}

// paginate is the paging of n sessions in face m: all on one page when they
// fit, else pages that give their last row to a page counter when the page has
// rows to spare.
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

// measure is the width in characters of each of cols over rows, and of a whole
// row, which has one space between columns.
func measure(rows []source.Row, cols []column) ([]int, int) {
	widths := make([]int, len(cols))
	total := len(cols) - 1
	for i, c := range cols {
		for _, r := range rows {
			widths[i] = max(widths[i], len([]rune(cell(r, c))))
		}
		total += widths[i]
	}
	return widths, total
}

// cell is a row's text in column c.
func cell(r source.Row, c column) string {
	switch c {
	case colUser:
		return r.User
	case colFrom:
		return r.From
	case colIdle:
		return r.Idle
	default:
		return r.Age
	}
}

// rowText is a session's cells padded into its columns: names and hosts line
// up on the left, times on the right.
func rowText(r source.Row, pl plan) string {
	parts := make([]string, len(pl.cols))
	for i, c := range pl.cols {
		if c == colIdle || c == colAge {
			parts[i] = padLeft(cell(r, c), pl.widths[i])
		} else {
			parts[i] = padRight(cell(r, c), pl.widths[i])
		}
	}
	return strings.Join(parts, " ")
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

// rowColor is a session's color: the login or logout color while it flashes,
// gray when it is at the console, else white. A 1-bit panel gets white always.
func rowColor(ctx style.StyleContext, r source.Row) color.Color {
	if mono(ctx) {
		return white
	}
	switch {
	case r.Tint == source.TintLogin:
		return loginGrn
	case r.Tint == source.TintLogout:
		return logoutRed
	case r.Local:
		return localGray
	}
	return white
}

// dimColor is the color of the page counter and the empty message: gray where
// the panel has levels, white where gray would vanish.
func dimColor(ctx style.StyleContext) color.Color {
	if mono(ctx) {
		return white
	}
	return localGray
}

// mono reports whether the panel is 1-bit, where gray text vanishes.
func mono(ctx style.StyleContext) bool {
	return texteffect.FadeStyleFor(ctx.Cap()) == texteffect.Dissolve
}

// emptyBuild is the view of a list with no sessions: the first wording that
// fits the width, centered. The last wording is shown whole in the smallest
// face when none fits.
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
	modekit.GuardEmptyItems(&vd)
	return vd
}
