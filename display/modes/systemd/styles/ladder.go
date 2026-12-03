package styles

import (
	"image"
	"image/color"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/backdrop"
	"github.com/databeast/cyberhud/display/widgets/greeble"
	"github.com/databeast/cyberhud/display/widgets/odometer"
	"github.com/databeast/cyberhud/display/widgets/sweep"
)

// ladderPaddingPct is the inset the ladder lays out against. Zero: the block
// is centred with room to spare on every panel that shows it, and the corner
// brackets sit in the corners, clear of a centred block.
const ladderPaddingPct = 0

// Footer widths reserved so the block does not change size as the counter
// ticks: "UP 12.3s" in full, "12.3s" short.
const (
	footerFullWidth  = 8
	footerShortWidth = 5
)

// tinyPanel is the shorter-side size below which the backdrop and brackets are
// dropped: there is no room for decoration around the content.
const tinyPanel = 48

// shimmerMinRow is the smallest row height a 1-bit panel shows the shimmer at.
// At smaller fonts a lone mote is the size of a glyph stroke and reads as one.
const shimmerMinRow = 12

var (
	ladderDone      = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	ladderPending   = color.RGBA{0x60, 0x60, 0x60, 0xFF}
	ladderFailed    = color.RGBA{0xFF, 0x30, 0x30, 0xFF}
	sweepColor      = color.RGBA{0xFF, 0xF0, 0xDC, 0xA0}
	shimmerColor    = color.RGBA{0xFF, 0xE6, 0xC8, 0x90}
	gridIntensity   = uint8(46)
	bracketDimRatio = 3 // brackets are accent * 3/4
)

// labelSet is which text variant of each row a layout uses (see FrameRow).
type labelSet int

const (
	setFull labelSet = iota
	setShort
	setBare
)

// rowKind is what a layout row holds.
type rowKind int

const (
	kindRung rowKind = iota
	kindSpacer
	kindFooter
	kindPips
)

type planRow struct {
	kind rowKind
	src  source.FrameRow
}

// plan is a solved layout: the form, the text variant, the tier, and the row
// solution, all measured against one font.
type plan struct {
	form   Form
	set    labelSet
	tier   tiercatalog.Tier
	m      layout.Metrics
	rows   []planRow
	widest int
	result layout.RowsResult
}

// ladderBuild is the adaptive engine every systemd style drives. It places the
// resolved boot-ladder frame (snap.Frame): every string, fade and progress
// arrives settled from the mode's animator, and this only chooses a form,
// sizes, positions and colors.
//
// Form choice: the richest form that fits (ladder, then tight, then focus),
// each tried with full labels before short ones, each at the largest font that
// fits both the panel width and height. Text is never cut; when no text form
// fits, the panel shows the stage pips alone.
func ladderBuild(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, p Params) style.ViewData {
	bridge := ctx.Layout(ladderPaddingPct)
	f := snap.Frame
	// On a 1-bit panel every color is white: an accent may land either side of
	// the on threshold, so color carries nothing there and markers carry state.
	accent := decoColor(ctx, resolveBootAccent(pol.ColorAccent, false))
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		vd := style.ViewData{}
		style.GuardEmptyItems(&vd)
		return vd
	}

	pl, ok := solve(ctx, bridge, f, p)
	var vd style.ViewData
	if ok {
		vd = placeText(ctx, bridge, f, pl, accent, pol)
	} else {
		vd = placePipsOnly(ctx, bridge, f, accent, completeColor(ctx, pol))
	}
	vd.PaddingPct = ladderPaddingPct

	// Decoration: backdrop beneath, brackets around, sweeps over. None of it on
	// a panel too small to spare the pixels.
	h := ctx.Hints()
	if min(h.PixelWidth, h.PixelHeight) >= tinyPanel {
		rowH := 0
		if ok {
			rowH = ctx.Entry(pl.tier).RowHeight
		}
		var deco []widgets.Sprite
		// Each decoration needs both the policy switch and the style's consent.
		fx := pol.Effects
		grid := fx.Grid() && !p.NoBackdrop
		shimmer := fx.Shimmer() && !p.NoBackdrop && !p.NoShimmer && shimmerAllowed(ctx, rowH)
		deco = append(deco, ladderBackdrop(ctx, accent, grid, shimmer)...)
		if fx.Brackets() && !p.NoChrome {
			deco = append(deco, ladderChrome(ctx, accent, f.ChromeRetract)...)
		}
		vd.Sprites = append(deco, vd.Sprites...)
	}
	style.GuardEmptyItems(&vd)
	return vd
}

// formsFrom is the order forms are tried in, starting at the requested one.
func formsFrom(want Form) []Form {
	all := []Form{FormLadder, FormTight, FormFocus}
	for i, f := range all {
		if f == want {
			return all[i:]
		}
	}
	if want == FormPips {
		return nil
	}
	return all
}

// solve finds the richest form, widest label set and largest tier that fit.
func solve(ctx style.StyleContext, bridge layout.LayoutCalculator, f source.Frame, p Params) (plan, bool) {
	ceiling := p.MaxTier
	if ceiling == "" {
		ceiling = tiercatalog.TierHuge
	}
	tiers := tiersDown(ctx, ceiling)
	for _, form := range formsFrom(p.Form) {
		sets := []labelSet{setFull, setShort}
		if form == FormFocus {
			sets = append(sets, setBare)
		}
		for _, set := range sets {
			rows := compose(form, f)
			widest := widestText(rows, set)
			probe := strings.Repeat("M", widest)
			for _, tier := range tiers {
				m := ctx.Metrics(tier)
				if !m.Fits(probe, bridge.AvailableContentWidth()) {
					continue
				}
				inputs := make([]layout.RowInput, len(rows))
				for i := range rows {
					inputs[i] = layout.RowInput{TextLen: widest, Font: m}
				}
				res := bridge.LayoutRows(inputs)
				if res.VisibleCount < len(rows) {
					continue
				}
				return plan{form: form, set: set, tier: tier, m: m, rows: rows, widest: widest, result: res}, true
			}
		}
	}
	return plan{}, false
}

// tiersDown is the catalog's tiers from ceiling down to the smallest, one per
// distinct font so the same face is never measured twice.
func tiersDown(ctx style.StyleContext, ceiling tiercatalog.Tier) []tiercatalog.Tier {
	all := ctx.FontCatalog().Tiers()
	ceil := tiercatalog.NormalizeTier(ceiling)
	var out []tiercatalog.Tier
	seen := map[string]bool{}
	started := false
	for i := len(all) - 1; i >= 0; i-- {
		t := tiercatalog.NormalizeTier(all[i])
		if t == ceil {
			started = true
		}
		if !started {
			continue
		}
		id := ctx.Entry(t).FontID
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, t)
	}
	return out
}

// compose lists the rows of a form.
func compose(form Form, f source.Frame) []planRow {
	var rows []planRow
	switch form {
	case FormLadder, FormTight:
		for _, r := range f.Rows {
			rows = append(rows, planRow{kind: kindRung, src: r})
		}
		if form == FormLadder {
			rows = append(rows, planRow{kind: kindSpacer})
		}
	case FormFocus:
		rows = append(rows, planRow{kind: kindPips})
		if i := currentRung(f); i >= 0 {
			rows = append(rows, planRow{kind: kindRung, src: f.Rows[i]})
		}
	}
	return append(rows, planRow{kind: kindFooter, src: f.Footer})
}

// currentRung is the rung a compact layout names: the first not yet reached.
// -1 once every rung is done (the footer then carries the news).
func currentRung(f source.Frame) int {
	for i, r := range f.Rows {
		if r.State != source.StageDone {
			return i
		}
	}
	return -1
}

// rowText is a row's text in a label set.
func rowText(r planRow, set labelSet) string {
	switch r.kind {
	case kindRung:
		switch set {
		case setFull:
			return r.src.Marker + " " + r.src.Label
		case setShort:
			return r.src.Marker + " " + r.src.Short
		default:
			return r.src.Short
		}
	case kindFooter:
		if set == setFull {
			return r.src.Text
		}
		return r.src.Short
	}
	return ""
}

// widestText is the widest row in a label set, with the footer's reserve.
func widestText(rows []planRow, set labelSet) int {
	w := footerShortWidth
	if set == setFull {
		w = footerFullWidth
	}
	for _, r := range rows {
		w = max(w, len([]rune(rowText(r, set))))
	}
	return w
}

// placeText emits the rows of a solved plan plus their row-tied sprites (the
// pips band, odometer readouts and sweeps).
func placeText(ctx style.StyleContext, bridge layout.LayoutCalculator, f source.Frame, pl plan, accent color.RGBA, pol source.Policy) style.ViewData {
	n := len(pl.rows)
	x := bridge.CenterX(pl.widest, pl.m)
	pending := pendingColor(ctx)

	items := make([]string, n)
	colors := make([]color.Color, n)
	fades := make([]texteffect.Fade, n)
	tiers := make([]tiercatalog.Tier, n)
	offsets := make([]style.TTYX, n)
	for i, r := range pl.rows {
		items[i] = rowText(r, pl.set)
		fades[i] = r.src.Fade
		tiers[i] = pl.tier
		offsets[i] = x
		colors[i] = rowColor(ctx, r.src.State, accent, pending)
		if r.kind == kindFooter && f.Complete {
			colors[i] = completeColor(ctx, pol)
		}
	}

	bands := rowBands(ctx, bridge, pl, x)
	var sprites []widgets.Sprite
	for i, r := range pl.rows {
		switch {
		case r.kind == kindPips:
			left, _ := bridge.ContentOrigin()
			band := image.Rect(left, bands[i].Min.Y, left+bridge.AvailableContentWidth(), bands[i].Max.Y)
			if s := stagePips(f, band, accent, completeColor(ctx, pol), failedColor(ctx), ctx.Entry(pl.tier).GlyphHeight); s != nil {
				sprites = append(sprites, *s)
			}
		case r.src.Count != nil:
			items[i] = ""
			c := *r.src.Count
			if pl.set != setFull {
				c.Prefix = c.ShortPrefix
			}
			if s := countSprite(ctx, pl.tier, bands[i], c, colors[i], r.src.Fade); s != nil {
				sprites = append(sprites, *s)
			}
		}
	}
	sprites = append(sprites, ladderSweeps(ctx, pl.rows, bands, f.PanelSweep)...)

	return style.ViewData{
		Items:        items,
		Colors:       colors,
		Fades:        fades,
		Tiers:        tiers,
		LineOffsets:  offsets,
		OffsetY:      pl.result.OffsetY,
		RowHeights:   pl.result.RowHeights,
		Spacing:      pl.result.Spacing,
		VisibleCount: pl.result.VisibleCount,
		Sprites:      sprites,
	}
}

// placePipsOnly is the form for panels too small for any text: the stage pips
// filling the content area, the footer's news carried by every pip filling in.
func placePipsOnly(ctx style.StyleContext, bridge layout.LayoutCalculator, f source.Frame, accent, complete color.RGBA) style.ViewData {
	ox, oy := bridge.ContentOrigin()
	area := image.Rect(ox, oy, ox+bridge.AvailableContentWidth(), oy+bridge.AvailableContentHeight())
	vd := style.ViewData{}
	if s := stagePips(f, area, accent, complete, failedColor(ctx), 0); s != nil {
		vd.Sprites = append(vd.Sprites, *s)
	}
	return vd
}

// stagePips draws one pip per rung, turning the complete color once boot is
// done. maxSize caps the pip edge (0: fill).
func stagePips(f source.Frame, band image.Rectangle, accent, complete, failed color.RGBA, maxSize int) *widgets.Sprite {
	states := make([]greeble.PipState, len(f.Rows))
	for i, r := range f.Rows {
		switch r.State {
		case source.StageDone:
			states[i] = greeble.PipFilled
		case source.StageActive:
			states[i] = greeble.PipActive
		case source.StageFailed:
			states[i] = greeble.PipFailed
		}
	}
	base := ladderDone
	if f.Complete {
		base = complete
	}
	return greeble.Pips(greeble.PipsConfig{
		Bounds:      band,
		States:      states,
		MaxSize:     maxSize,
		Color:       base,
		ActiveColor: accent,
		FailedColor: failed,
		ActiveLit:   f.ActiveLit,
	})
}

// rowBands is each row's pixel rectangle on the panel: the width of the text
// block, the height the row solver gave it. It is the geometry the renderer
// draws the rows at, so sprites placed in a band line up with the text.
func rowBands(ctx style.StyleContext, bridge layout.LayoutCalculator, pl plan, x style.TTYX) []image.Rectangle {
	origin := bridge.TTYToPixel(x, pl.result.OffsetY)
	width := pl.widest * ctx.Entry(pl.tier).GlyphAdvance
	bands := make([]image.Rectangle, len(pl.rows))
	y := origin.Y
	for i := range bands {
		rh := 0
		if i < len(pl.result.RowHeights) {
			rh = pl.result.RowHeights[i]
		}
		bands[i] = image.Rect(origin.X, y, origin.X+width, y+rh)
		y += rh + pl.result.Spacing
	}
	return bands
}

// countSprite draws a counting row on odometer wheels, in the row's face,
// color and fade.
func countSprite(ctx style.StyleContext, tier tiercatalog.Tier, band image.Rectangle,
	c source.Count, fg color.Color, fade texteffect.Fade) *widgets.Sprite {
	// An unknown ID leaves face nil, and the odometer falls back to the default face.
	face, _ := font.Get(ctx.Entry(tier).FontID)
	r, g, b, a := fg.RGBA()
	s := odometer.Render(odometer.Config{
		Bounds:       band,
		Font:         face,
		Foreground:   color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)},
		Prefix:       c.Prefix,
		Suffix:       c.Suffix,
		Decimals:     c.Decimals,
		Digits:       c.Digits,
		BlankLeading: c.BlankLeading,
	}, c.Value)
	if s != nil {
		if img, ok := s.Image.(*image.RGBA); ok {
			texteffect.Apply(img, band.Min, fade, ctx.Cap().FadeStyle())
		}
	}
	return s
}

// ladderSweeps places the scanline passes from the animation frame: a pass
// left to right across each just-reached rung, sized to the text block, and a
// downward pass over the whole panel when boot completes.
func ladderSweeps(ctx style.StyleContext, rows []planRow, bands []image.Rectangle, panel texteffect.Progress) []widgets.Sprite {
	dissolve := ctx.Cap().FadeStyle() == texteffect.Dissolve
	var out []widgets.Sprite
	for i, r := range rows {
		if r.kind != kindRung {
			continue
		}
		band := bands[i]
		if s := sweep.Scanline(sweep.ScanlineConfig{
			Bounds:    band,
			Direction: sweep.Right,
			Thickness: 2,
			Trail:     band.Dx() / 3,
			Color:     sweepColor,
			Dissolve:  dissolve,
		}, r.src.Sweep); s != nil {
			out = append(out, *s)
		}
	}
	h := ctx.Hints()
	if s := sweep.Scanline(sweep.ScanlineConfig{
		Bounds:    image.Rect(0, 0, h.PixelWidth, h.PixelHeight),
		Direction: sweep.Down,
		Thickness: 2,
		Trail:     h.PixelHeight / 4,
		Color:     sweepColor,
		Dissolve:  dissolve,
	}, panel); s != nil {
		out = append(out, *s)
	}
	return out
}

// frameTime is the instant decoration animates at: the frame time on a fast
// panel, the zero time (settled) on a slow one.
func frameTime(ctx style.StyleContext) time.Time {
	if !ctx.Cap().Fast() {
		return time.Time{}
	}
	return ctx.FrameTime()
}

// shimmerAllowed reports whether the shimmer suits the panel: never on a slow
// panel (a frozen noise field reads as dirt), and on 1-bit panels only at
// fonts large enough that a mote cannot pass for part of a glyph.
func shimmerAllowed(ctx style.StyleContext, rowH int) bool {
	if !ctx.Cap().Fast() {
		return false
	}
	if ctx.Cap().FadeStyle() == texteffect.Dissolve && rowH < shimmerMinRow {
		return false
	}
	return true
}

// pendingColor is the color of rungs not yet reached: gray where the panel has
// gray levels, white on 1-bit panels where gray text vanishes (the "[ ]"
// marker tells them apart there).
func pendingColor(ctx style.StyleContext) color.RGBA {
	if ctx.Cap().FadeStyle() == texteffect.Dissolve {
		return ladderDone
	}
	return ladderPending
}

// ladderBackdrop is the faint moving floor behind the ladder: a grid in the
// accent color drifting slowly down and right, and a sparse warm shimmer, each
// drawn only when enabled. Both sit beneath the text (Z: -1). A slow panel
// gets the settled frame.
func ladderBackdrop(ctx style.StyleContext, accent color.RGBA, grid, shimmer bool) []widgets.Sprite {
	h := ctx.Hints()
	bounds := image.Rect(0, 0, h.PixelWidth, h.PixelHeight)
	at := frameTime(ctx)
	dissolve := ctx.Cap().FadeStyle() == texteffect.Dissolve

	gridColor := decoColor(ctx, accent)
	gridColor.A = gridIntensity
	var out []widgets.Sprite
	if grid {
		if g := backdrop.Grid(backdrop.GridConfig{
			Bounds:   bounds,
			Spacing:  20,
			DriftX:   3,
			DriftY:   5,
			Color:    gridColor,
			Dissolve: dissolve,
		}, at); g != nil {
			out = append(out, *g)
		}
	}
	if !shimmer {
		return out
	}
	if s := backdrop.Shimmer(backdrop.ShimmerConfig{
		Bounds:   bounds,
		Cell:     7,
		Density:  0.3,
		Color:    shimmerColor,
		Dissolve: dissolve,
		Seed:     0x5157,
	}, at); s != nil {
		out = append(out, *s)
	}
	return out
}

// ladderChrome is the corner brackets framing the panel, in a dimmed accent,
// breathing slowly. retract comes from the animation frame (entrance/outro).
func ladderChrome(ctx style.StyleContext, accent color.RGBA, retract texteffect.Progress) []widgets.Sprite {
	h := ctx.Hints()
	c := decoColor(ctx, accent)
	dim := color.RGBA{
		uint8(uint16(c.R) * uint16(bracketDimRatio) / 4),
		uint8(uint16(c.G) * uint16(bracketDimRatio) / 4),
		uint8(uint16(c.B) * uint16(bracketDimRatio) / 4),
		0xFF,
	}
	if ctx.Cap().FadeStyle() == texteffect.Dissolve {
		dim = c // a dimmed color may fall below a 1-bit panel's on threshold
	}
	b := greeble.Brackets(greeble.BracketsConfig{
		Bounds:    image.Rect(0, 0, h.PixelWidth, h.PixelHeight),
		Inset:     max(2, h.PixelWidth/60),
		Thickness: max(1, h.PixelWidth/120),
		Color:     dim,
		Breathe:   4 * time.Second,
		Retract:   retract,
	}, frameTime(ctx))
	if b == nil {
		return nil
	}
	return []widgets.Sprite{*b}
}

// completeColor is the boot-complete color: green, or white on a 1-bit panel.
func completeColor(ctx style.StyleContext, pol source.Policy) color.RGBA {
	return decoColor(ctx, resolveBootAccent(pol.ColorAccent, true))
}

// decoColor is the base color for decoration: the accent, or white on a 1-bit
// panel, where an accent's luminance may land either side of the on threshold.
func decoColor(ctx style.StyleContext, accent color.RGBA) color.RGBA {
	if ctx.Cap().FadeStyle() == texteffect.Dissolve {
		return ladderDone
	}
	return accent
}

// failedColor is the failed-rung color: red, or white on a 1-bit panel where
// red falls below the on threshold (the "[!]" marker and the pip's cross carry
// the state there).
func failedColor(ctx style.StyleContext) color.RGBA {
	return decoColor(ctx, ladderFailed)
}

func rowColor(ctx style.StyleContext, s source.StageState, accent, pending color.RGBA) color.Color {
	switch s {
	case source.StageDone:
		return ladderDone
	case source.StageActive:
		return accent
	case source.StageFailed:
		return failedColor(ctx)
	default:
		return pending
	}
}
