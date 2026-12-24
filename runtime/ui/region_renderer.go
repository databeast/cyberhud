package ui

import (
	"image"
	"image/color"
	"log"
	"sort"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/highlight"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/wallpaper"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/hardware/panelcap"
	hostport "github.com/databeast/cyberhud/runtime"
)

// RegionRenderer implements region.Renderer. It renders a region's content by
// calling the Region's active ModeInstance directly.
type RegionRenderer struct {
	// host reports a shutdown under way, for the shutdown takeover. Nil
	// disables it.
	host         hostport.HostLifecycle
	shutdownMode modeapi.ModeID // the mode the takeover switches to
	// takeoverFailed records regions whose shutdown takeover failed, so it is
	// tried and logged once. Touched only on the render goroutine.
	takeoverFailed map[*region.Region]bool

	// styleLog is the last mode:style logged per region name.
	styleLog sync.Map
	// logf receives the renderer's log lines; log.Printf by default.
	logf func(format string, args ...any)

	// decor holds each region's decoration state across frames.
	decorMu sync.Mutex
	decor   map[*region.Region]*regionDecor
	// reservedLogged records, per region, the sprite labels already logged
	// for a reserved depth. Guarded by decorMu.
	reservedLogged map[*region.Region]map[string]bool
}

// dropReservedSprites returns the style's sprites without those at depths
// reserved for the framework's decorations, logging each offending sprite
// once per region and label. The slice belongs to the mode, which may hand
// the same one back every frame, so it is never modified: a clean view is
// returned as it is, and only a view with a reserved sprite is copied.
func (rr *RegionRenderer) dropReservedSprites(r *region.Region, mode, style string, sprites []widgets.Sprite) []widgets.Sprite {
	var kept []widgets.Sprite // nil until the first reserved sprite
	for i, s := range sprites {
		if !s.Z.Reserved() {
			if kept != nil {
				kept = append(kept, s)
			}
			continue
		}
		if kept == nil {
			kept = make([]widgets.Sprite, i, len(sprites)-1)
			copy(kept, sprites[:i])
		}
		if rr.firstReservedLog(r, s.Label) {
			rr.logf("sprite: region=%s mode=%s style=%s label=%q dropped: depth %d is reserved for framework decorations",
				r.Name(), mode, style, s.Label, s.Z)
		}
	}
	if kept == nil {
		return sprites
	}
	return kept
}

// firstReservedLog reports whether label is new for r, and records it.
func (rr *RegionRenderer) firstReservedLog(r *region.Region, label string) bool {
	rr.decorMu.Lock()
	defer rr.decorMu.Unlock()
	if rr.reservedLogged == nil {
		rr.reservedLogged = map[*region.Region]map[string]bool{}
	}
	seen := rr.reservedLogged[r]
	if seen == nil {
		seen = map[string]bool{}
		rr.reservedLogged[r] = seen
	}
	if seen[label] {
		return false
	}
	seen[label] = true
	return true
}

// regionDecor is one region's decoration state: the live border frame, and
// the mode instance and instant it last drew for.
type regionDecor struct {
	inst   modeapi.ModeInstance
	last   time.Time
	border border.Decorator
	sel    selection
}

// selection is a list's selected row and the instant the selection moved to
// it, for the highlight effects.
type selection struct {
	seen bool
	row  int
	at   time.Time
}

// track records the view's selected row at now and returns the time since the
// selection moved to it. The selection a list opens with plays no select
// effect: it counts as having moved settle earlier, so its idle effect runs
// from the first frame.
func (s *selection) track(row int, now time.Time, settle time.Duration) time.Duration {
	switch {
	case !s.seen:
		s.seen, s.row, s.at = true, row, now.Add(-settle)
	case row != s.row:
		s.row, s.at = row, now
	}
	return now.Sub(s.at)
}

// maxDecorStep caps one frame's decoration animation advance, so a stalled
// frame does not make an animation jump.
const maxDecorStep = 100 * time.Millisecond

// decorate adds the active mode's decorations to the view's sprites, at their
// reserved depths: the wallpaper at the very bottom, the border frame above it
// (background) or above everything (foreground). They are the decorations
// the view's style was built with, or for a view built without a style, the
// mode's own settings and defaults.
//
// It returns the selected row's highlight for a navigable list, or nil when
// the view has no selection.
func (rr *RegionRenderer) decorate(r *region.Region, inst modeapi.ModeInstance, v *style.ViewData) *highlight.Row {
	panel := decorations.PanelFor(r.TextHints())

	rr.decorMu.Lock()
	if rr.decor == nil {
		rr.decor = map[*region.Region]*regionDecor{}
	}
	rd := rr.decor[r]
	if rd == nil {
		rd = &regionDecor{}
		rr.decor[r] = rd
	}
	rr.decorMu.Unlock()

	now := r.Clock().Now()
	if rd.inst != inst {
		rd.inst = inst
		rd.last = time.Time{}
		rd.border.Reset()
		rd.sel = selection{}
	}
	var elapsed time.Duration
	if !rd.last.IsZero() {
		elapsed = now.Sub(rd.last)
		if elapsed < 0 {
			elapsed = 0
		}
		if elapsed > maxDecorStep {
			elapsed = maxDecorStep
		}
	}
	rd.last = now

	// The decorations the style was built with; a view built without a style
	// gets the mode's own.
	var d style.Decor
	if v.Decor != nil {
		d = *v.Decor
	} else {
		d = style.ResolveDecor(modeapi.ModeID(inst.ID()), nil, r.TextHints())
	}

	// No accent is the zero color, which the decorations draw white.
	accent := v.Accent.Or(color.RGBA{})
	v.Sprites = border.Place(v.Sprites, rd.border.Sprite(d.Border, panel, accent, elapsed))
	v.Sprites = wallpaper.Place(v.Sprites, wallpaper.Sprites(d.Wallpaper, panel, accent, now))

	cursor := v.Cursor.Row()
	if !v.IsNavigable() || cursor < 0 || cursor >= len(v.Text.Rows) {
		return nil
	}
	since := rd.sel.track(cursor, now, d.Highlight.Select.Duration())
	row := highlight.Apply(d.Highlight, v.Text.Rows[cursor].Text, since, panel.Fast, uint32(cursor)+1)
	return &row
}

// Forget drops the decoration state kept for r. The render loop calls it for
// each region a layout replacement removes, so the map does not grow with
// every layout change. It implements region.RegionForgetter.
func (rr *RegionRenderer) Forget(r *region.Region) {
	rr.decorMu.Lock()
	delete(rr.decor, r)
	delete(rr.reservedLogged, r)
	rr.decorMu.Unlock()
}

// RegionRendererOption configures a RegionRenderer at construction time.
type RegionRendererOption func(*RegionRenderer)

// WithShutdownTakeover makes every region show mode while h reports the host
// shutting down.
func WithShutdownTakeover(h hostport.HostLifecycle, mode modeapi.ModeID) RegionRendererOption {
	return func(rr *RegionRenderer) { rr.host, rr.shutdownMode = h, mode }
}

// WithLogf sends the renderer's log lines (style selection) to logf instead
// of the standard logger. The snapshot harness passes t.Logf, so a render's
// lines belong to its test and print only when it fails or runs verbose.
func WithLogf(logf func(format string, args ...any)) RegionRendererOption {
	return func(rr *RegionRenderer) { rr.logf = logf }
}

// NewRegionRenderer creates a RegionRenderer with the given configuration.
func NewRegionRenderer(opts ...RegionRendererOption) *RegionRenderer {
	rr := &RegionRenderer{
		logf: log.Printf,
	}
	for _, opt := range opts {
		opt(rr)
	}
	return rr
}

// Render implements region.Renderer. It renders the current frame for the given
// Region by calling the active ModeInstance's BuildView directly. A region with
// no instance is skipped; the render loop activates each region's mode before
// its first frame.
func (rr *RegionRenderer) Render(r *region.Region, lc region.LoopControl) error {
	// Fix this frame's animation instant before anything reads it. This
	// precedes the takeover so a mode activated by a switch this pass records
	// its start at the same instant its first view is built at.
	r.Clock().BeginFrame()

	rr.takeOver(r, lc)

	inst := r.Instance()
	if inst == nil {
		return nil
	}

	surf := r.Surface()
	if surf == nil {
		return nil
	}

	surf.Clear(colBackground)

	// Build the frame.
	//
	// BuildView is called once per frame. It takes no arguments, so a mode cannot
	// observe a renderer row budget and a second call could only return the same
	// view. The row budget travels the other way, from the style to the
	// renderer, as ViewData.VisibleCount.
	v := inst.BuildView()

	// Depths at the extremes of the range belong to the framework's
	// decorations, added below; a style's sprite there is dropped.
	v.Sprites = rr.dropReservedSprites(r, inst.ID(), v.StyleReport.Name, v.Sprites)

	// The framework's decorations (wallpaper, border frame, selection
	// highlight), configured per mode by the wallpaper_*, border_* and
	// highlight_* keys.
	hl := rr.decorate(r, inst, &v)

	// Log style selection (deduplicated — only emits on change).
	rr.logStyleSelection(r.Name(), inst.ID(), v.StyleReport)

	// The text block, as the per-row data the draw path reads.
	rv := rowsOf(v)

	// Establish the baseline face before drawing, then let per-row IDs override it.
	//
	// The baseline face is the catalog's normal tier (TextHints.Baseline). A mode
	// that measures with the baseline metrics and emits no per-row font IDs must be
	// drawn with the face those metrics describe, or it measures with one font and
	// is drawn with another. Without this the surface would keep font.Default()
	// (spleen-5x8) regardless of what the catalog selected.
	rr.setBaselineFont(surf, r.TextHints())

	if len(rv.FontIDs) > 0 {
		rr.setFont(surf, rv.FontIDs[0])
	}

	// Construct a LayoutCalculator for content positioning from the Region's
	// TextHints, using the same padding the style laid out against.
	//
	// The padding must match. Styles obtain their calculator from
	// StyleContext.Layout(pct) with a padding of their choosing. A renderer
	// bridge with a different padding would draw into a different content width
	// than the style centred its rows against, so the text would sit off centre
	// by the inset. TextBlock.PaddingPct carries the style's value here.
	bridge := layout.NewLayoutBridge(r.TextHints(), layout.BridgeConfig{
		PaddingPct: rv.PaddingPct,
	})

	// Best-effort text fit: for views with no explicit tier or font declarations,
	// select the largest tier whose font allows each row's full text to fit within
	// the content width. Without this, bare-string rows always render at the
	// baseline (TierNormal), which on high-PPI small panels resolves to a
	// physically-sized font that may be far too wide for the pixel budget.
	resolveTextFitFonts(&rv, r.TextHints().Catalog, bridge.AvailableContentWidth())

	// Compositing depth. The text/cell plane is the fixed datum, drawn at depth 0.
	// Sprites are drawn in ascending Z order around it: anything with Z < 0 sinks
	// beneath the text (a full-panel gradient or backdrop), everything else (the
	// default Z: 0 included) draws on top of it. Splitting the sprite list here,
	// instead of drawing the text and then every sprite, is what lets a style put
	// a backdrop behind text with a single Z: -1 rather than silently burying the
	// text under an opaque full-panel sprite.
	below, above := splitSpritesByDepth(v.Sprites)

	// Below-text sprites first, so the text plane lands on top of them.
	rr.renderSprites(surf, below)

	// A navigable list is windowed and cursor-highlighted; everything else is a
	// centred static block. The distinction is derived from the view's own
	// navigation state, not a separate flag — see ViewData.IsNavigable.
	// What the region's own screen can show decides highlight contrast and how
	// fades are drawn, so each region of a mixed panel draws for its screen.
	capability := r.TextHints().Capability
	if v.IsNavigable() {
		rr.renderItems(surf, rv, bridge, capability, hl)
	} else {
		rr.renderStaticItems(surf, rv, bridge, capability)
	}

	// Sprites are positioned in absolute panel coordinates by the style, not relative
	// to the text content area. That is deliberate — sprite placement is intentionally
	// freeform, and widgets frequently want to sit outside the text insets (the framework's
	// border frame hugs the panel edge). Do not route Sprite bounds through the
	// LayoutCalculator.
	//
	// Above-text sprites last, composited over the text plane.
	rr.renderSprites(surf, above)

	return nil
}

// resolveTextFitFonts is the renderer's best-effort fallback for rows that
// carry no font of their own. It selects one face for every row: the largest
// tier whose glyph advance lets the longest row fit whole within
// contentWidth. A row's size would otherwise vary with its length alone,
// which a reader takes to mean something.
//
// If no tier fits even at the smallest available face (the longest row is
// genuinely too long for the region), the smallest face is chosen so that
// truncation clips as few characters as possible.
//
// No-op when any row names its font, when v has no rows, when the catalog
// has no pixel width, or when contentWidth is zero or negative.
func resolveTextFitFonts(v *rowView, catalog tiercatalog.Catalog, contentWidth int) {
	if len(v.FontIDs) > 0 {
		return
	}
	if len(v.Items) == 0 || catalog.PixelWidth() == 0 || contentWidth <= 0 {
		return
	}

	// Collect catalog entries in descending tier order (largest font first).
	// Monotonicity enforcement means adjacent tiers can share the same face;
	// deduplicate so we do not redundantly re-check the same advance budget.
	tiers := catalog.Tiers() // ascending order
	type faceEntry struct {
		fontID  string
		advance int
	}
	seen := make(map[string]struct{}, len(tiers))
	// descending: iterate tiers in reverse
	candidates := make([]faceEntry, 0, len(tiers))
	for i := len(tiers) - 1; i >= 0; i-- {
		entry, ok := catalog.Get(tiers[i])
		if !ok || entry.GlyphAdvance <= 0 || entry.FontID == "" {
			continue
		}
		if _, dup := seen[entry.FontID]; dup {
			continue
		}
		seen[entry.FontID] = struct{}{}
		candidates = append(candidates, faceEntry{fontID: entry.FontID, advance: entry.GlyphAdvance})
	}
	if len(candidates) == 0 {
		return
	}

	// One face for the whole block, sized by its longest row: rows drawn in
	// different sizes would read as rows of different importance.
	longest := 0
	for _, text := range v.Items {
		longest = max(longest, utf8.RuneCountInString(text))
	}
	chosen := candidates[len(candidates)-1].fontID // smallest as fallback
	for _, c := range candidates {
		if longest == 0 || c.advance*longest <= contentWidth {
			chosen = c.fontID
			break
		}
	}
	fontIDs := make([]string, len(v.Items))
	for i := range fontIDs {
		fontIDs[i] = chosen
	}
	v.FontIDs = fontIDs
}

// setBaselineFont points the surface at the face whose metrics the region advertises
// as its baseline glyph metrics.
//
// No-op when the region has no catalog: the surface then keeps font.Default(), whose
// metrics tiercatalog.Catalog.Entry also reports in that situation, so the two remain
// in agreement.
func (rr *RegionRenderer) setBaselineFont(surf *surface.Surface, hints textlayout.TextHints) {
	if hints.Catalog.PixelWidth() == 0 {
		return
	}
	if entry := hints.Catalog.Entry(tiercatalog.TierNormal); entry.FontID != "" {
		rr.setFont(surf, entry.FontID)
	}
}

// setFont switches the surface to the given font ID. An unregistered ID falls
// back to the default face, and Surface.SetFontID logs it once. Font IDs
// originate from the region's catalog so they should always resolve.
func (rr *RegionRenderer) setFont(surf *surface.Surface, id string) {
	if id == "" {
		return
	}
	surf.SetFontID(id)
}

// --- layout helpers ---

// rowHeight reports a fallback row height from whatever face the surface currently
// holds.
//
// Callers should prefer the style's own per-row heights via staticRowHeight. This
// is order-dependent by nature: the "current" face is whichever row was drawn last,
// including the last row of the previous frame. It is used only for views that
// supply no RowHeights.
func (rr *RegionRenderer) rowHeight(surf *surface.Surface) int {
	if rh := surf.FontMetrics().RowHeight; rh > 0 {
		return rh
	}
	return defaultRowHeight
}

// maxVisible is the fallback row budget, used only when a view supplies no
// VisibleCount. It inherits rowHeight's order-dependence and cannot be correct for
// rows at differing tiers, since there is no single row height to divide by.
func (rr *RegionRenderer) maxVisible(surf *surface.Surface) int {
	rh := rr.rowHeight(surf)
	visible := surf.Bounds().Max.Y / rh
	if visible < 1 {
		return 1
	}
	return visible
}

// --- rendering helpers ---

// renderItems draws a scrolling, cursor-navigable list of rows.
//
// It honours the same layout contract as renderStaticItems — per-row heights,
// inter-row spacing, per-row horizontal offsets and the style's own row budget all
// come from ViewData rather than being re-derived here. Only the list-specific
// behaviour differs: rows are windowed from TopRow and the row at Cursor is drawn
// highlighted.
//
// Those values matter for list views too: a style may mix tiers and supply its
// own per-row offsets and visible count. Positioning every row with one global
// row height would render such a view left-aligned with overlapping or gapped
// rows.
//
// OffsetY is treated as it is in the static path: the block's top, measured from
// the content origin. For a list that scrolls, a style will normally leave it zero.
//
// hl is the selected row's highlight effect for this frame (nil for none): its
// label, fade, how much of the bar is drawn and where the scan line sits.
func (rr *RegionRenderer) renderItems(surf *surface.Surface, v rowView, bridge layout.LayoutCalculator, capability panelcap.Capability, hl *highlight.Row) {
	if hl != nil {
		v = withHighlight(v, *hl)
	}
	items := v.Items
	cursor, topRow := v.Cursor.Row(), v.TopRow

	m := surf.FontMetrics()
	wContentLeft, _ := bridge.ContentOrigin()
	contentLeft := int(wContentLeft) // world pixels
	contentWidth := bridge.AvailableContentWidth()

	// Window the list, then bound it by the style's row budget when it supplied
	// one. The fallback measures with whichever face the surface currently holds,
	// which cannot be right for mixed-tier rows.
	start := 0
	if topRow > 0 && topRow < len(items) {
		start = topRow
	}
	visible := items[start:]
	if n := rr.staticVisibleCount(surf, v); n < len(visible) {
		visible = visible[:n]
	}

	_, wContentY := bridge.ContentOrigin()
	contentY := int(wContentY)     // world pixels
	y := contentY + int(v.OffsetY) // TTY-block offset → world: add content origin

	for i, item := range visible {
		absIdx := start + i
		if v.FontIDs != nil && absIdx < len(v.FontIDs) {
			rr.setFont(surf, v.FontIDs[absIdx])
			m = surf.FontMetrics()
		}
		rh := rr.staticRowHeight(v, absIdx, m)
		textY := y + 1
		if m.GlyphHeight > 0 {
			textY = y + max(0, (rh-m.GlyphHeight)/2)
		}
		// Highlight is opt-in: Row() is -1 when no row is selected, so it never
		// matches and the row draws plain.
		highlighted := cursor >= 0 && absIdx == cursor
		var bg, fg color.Color
		if highlighted {
			bg = colHighlight
			fg = textOnBg(colHighlight, capability)
		} else {
			bg = colBackground
			fg = colText
		}
		if v.Colors != nil && absIdx < len(v.Colors) && v.Colors[absIdx] != nil {
			fg = v.Colors[absIdx]
			if capability.Mono() && highlighted {
				fg = textOnBg(bg, capability)
			}
		}
		if highlighted && hl != nil {
			drawHighlightBar(surf, image.Rect(contentLeft, y, contentLeft+contentWidth, y+rh), bg, fg, *hl)
		} else {
			surf.DrawRect(image.Rect(contentLeft, y, contentLeft+contentWidth, y+rh), bg)
		}

		baseX := contentLeft
		if v.LineOffsets != nil && absIdx < len(v.LineOffsets) {
			baseX += int(v.LineOffsets[absIdx]) // TTY → world
		}
		rr.drawRowText(surf, baseX, textY, item, fg, v, absIdx, capability)

		y += rh
		if i < len(visible)-1 {
			y += v.Spacing
		}
	}
}

// withHighlight is v with the selected row's label and fade replaced by the
// highlight effect's. The fade composes with the row's own: the larger wins.
func withHighlight(v rowView, hl highlight.Row) rowView {
	cursor := v.Cursor.Row()
	if cursor < 0 || cursor >= len(v.Items) {
		return v
	}
	items := append([]string(nil), v.Items...)
	items[cursor] = hl.Text
	v.Items = items
	if hl.Fade != texteffect.Visible {
		fades := make([]texteffect.Fade, len(items))
		copy(fades, v.Fades)
		fades[cursor] = max(fades[cursor], hl.Fade)
		v.Fades = fades
	}
	return v
}

// scanWidth is the scan line's width in pixels.
const scanWidth = 2

// drawHighlightBar draws the selected row's bar in rect: the row background
// across it, the bar over the share hl.Bar from the left, and the scan line,
// in the label's color, where hl.Scan places it.
func drawHighlightBar(surf *surface.Surface, rect image.Rectangle, bar, label color.Color, hl highlight.Row) {
	w := rect.Dx()
	if hl.Bar < 1 {
		surf.DrawRect(rect, colBackground)
		rect.Max.X = rect.Min.X + int(float64(w)*max(0, hl.Bar))
	}
	surf.DrawRect(rect, bar)
	if hl.Scan >= 0 && w > scanWidth {
		x := rect.Min.X + int(hl.Scan*float64(w-scanWidth))
		surf.DrawRect(image.Rect(x, rect.Min.Y, x+scanWidth, rect.Max.Y), label)
	}
}

// drawRowText draws one row's text, applying the view's per-row fade when it has
// one. Both row paths go through here so a fade means the same thing in a list
// and in a static block. A 1-bit panel dissolves the fade through an
// ordered-dither mask; every other panel blends smoothly.
func (rr *RegionRenderer) drawRowText(surf *surface.Surface, x, y int, text string, fg color.Color, v rowView, row int, capability panelcap.Capability) {
	draw := surf.DrawText
	if v.Fades != nil && row < len(v.Fades) && v.Fades[row].Clamp() != texteffect.Visible {
		fade, fadeStyle := v.Fades[row], texteffect.FadeStyleFor(capability)
		draw = func(x, y int, text string, fg color.Color) { surf.DrawTextFaded(x, y, text, fg, fade, fadeStyle) }
	}
	if v.Spans == nil || row >= len(v.Spans) || len(v.Spans[row]) == 0 {
		draw(x, y, text, fg)
		return
	}

	// A row with colour runs of its own: each run is drawn where its first
	// character falls, at the font's fixed advance. Text no run covers, and a
	// run with no colour, draw in the row's.
	advance := surf.FontMetrics().GlyphAdvance
	drawRun := func(from, to int, c color.Color) {
		if from >= to {
			return
		}
		if c == nil {
			c = fg
		}
		draw(x+utf8.RuneCountInString(text[:from])*advance, y, text[from:to], c)
	}
	pos := 0
	for _, seg := range v.Spans[row] {
		start, end := max(seg.Start, pos), min(seg.Start+seg.Length, len(text))
		if start >= end {
			continue
		}
		drawRun(pos, start, nil)
		drawRun(start, end, seg.Color)
		pos = end
	}
	drawRun(pos, len(text), nil)
}

// renderStaticItems draws a centered, non-scrolling block of rows.
//
// Rows may each use a different font, so vertical advance is per-row rather than a
// single global row height. When the style supplied RowHeights and Spacing, those
// are used verbatim: the style already solved the fit against the panel, and
// re-deriving it here would disagree with the OffsetY it centered the block with.
// Otherwise each row advances by its own font's RowHeight.
func (rr *RegionRenderer) renderStaticItems(surf *surface.Surface, v rowView, bridge layout.LayoutCalculator, capability panelcap.Capability) {
	visible := v.Items
	if n := rr.staticVisibleCount(surf, v); n < len(visible) {
		visible = visible[:n]
	}
	m := surf.FontMetrics()

	// OffsetY is relative to the content origin (the same reference frame as
	// bridge.CenterBlockY and the style's layout arithmetic), including when it
	// is zero: a zero offset puts the block at the top of the content area, not
	// the top of the surface.
	_, wContentY := bridge.ContentOrigin()
	contentY := int(wContentY)     // world pixels
	y := contentY + int(v.OffsetY) // TTY-block offset → world: add content origin
	wContentLeft, _ := bridge.ContentOrigin()
	contentLeft := int(wContentLeft) // world pixels

	for i, item := range visible {
		if v.FontIDs != nil && i < len(v.FontIDs) {
			_ = surf.SetFontID(v.FontIDs[i])
			m = surf.FontMetrics()
		}

		rh := rr.staticRowHeight(v, i, m)

		textY := y + 1
		if m.GlyphHeight > 0 {
			textY = y + max(0, (rh-m.GlyphHeight)/2)
		}
		// No per-row background fill: the surface was cleared at the top of the
		// frame, and a static block has no highlight to paint. Filling here would
		// erase any Z<0 backdrop sprite behind the text in a band per row.
		baseX := contentLeft
		if v.LineOffsets != nil && i < len(v.LineOffsets) {
			baseX += int(v.LineOffsets[i]) // TTY → world
		}
		var fg color.Color = colText
		if v.Colors != nil && i < len(v.Colors) && v.Colors[i] != nil {
			fg = v.Colors[i]
		}
		rr.drawRowText(surf, baseX, textY, item, fg, v, i, capability)

		y += rh
		if i < len(visible)-1 {
			y += v.Spacing
		}
	}
}

// staticRowHeight returns the pixel height of row i, preferring the height the
// style computed and falling back to the row's font metrics.
//
// Preferring the style's value is not redundant with reading the font metrics: the
// style's OffsetY was centred against these specific heights, so substituting a
// different height for any row shifts the block off centre by the difference.
func (rr *RegionRenderer) staticRowHeight(v rowView, i int, m font.Metrics) int {
	if v.RowHeights != nil && i < len(v.RowHeights) && v.RowHeights[i] > 0 {
		return v.RowHeights[i]
	}
	if m.RowHeight > 0 {
		return m.RowHeight
	}
	return defaultRowHeight
}

// staticVisibleCount returns how many rows to draw.
//
// The style's own answer wins when it supplied one. It solved the fit against the
// real per-row font metrics via FitRows, which the renderer cannot reproduce: the
// fallback below divides the region height by a single row height, and with rows at
// different tiers there is no single row height that is correct. On the clock's
// 480x800 view, for instance, the rows are 66, 34 and 34 pixels tall.
//
// The fallback also measures against whatever face the surface currently holds,
// which is the previous frame's last row, making it order-dependent. It applies
// only to a view that emits a zero VisibleCount.
func (rr *RegionRenderer) staticVisibleCount(surf *surface.Surface, v rowView) int {
	if v.VisibleCount > 0 {
		return v.VisibleCount
	}
	return rr.maxVisible(surf)
}

// splitSpritesByDepth partitions sprites into those drawn beneath the text plane
// (Z < 0) and those drawn above it (Z >= 0, the default), each stably ordered by
// ascending Z. Declaration order breaks ties within a depth, preserving the
// compositor's insertion-order-is-z-order contract inside each band.
//
// The returned slices are copies; the input is not mutated. The common case —
// every sprite at the default Z: 0 — yields an empty below slice and an above
// slice in the original order.
func splitSpritesByDepth(sprites []widgets.Sprite) (below, above []widgets.Sprite) {
	for _, sp := range sprites {
		if sp.Z < 0 {
			below = append(below, sp)
		} else {
			above = append(above, sp)
		}
	}
	// Stable so equal-Z sprites keep declaration order.
	sort.SliceStable(below, func(i, j int) bool { return below[i].Z < below[j].Z })
	sort.SliceStable(above, func(i, j int) bool { return above[i].Z < above[j].Z })
	return below, above
}

func (rr *RegionRenderer) renderSprites(surf *surface.Surface, sprites []widgets.Sprite) {
	for _, sp := range sprites {
		if sp.Image == nil {
			continue
		}
		if place := sp.Placement(); place.Scaled {
			surf.DrawImageScaled(sp.Image, place.Rect)
		} else {
			surf.DrawImage(sp.Image, place.Rect.Min)
		}
	}
}

// textOnBg returns the appropriate text colour for drawing on bg.
// On a 1-bit panel it inverts to black when the background maps to an
// "on" pixel, ensuring text is always legible on a 1-bit OLED.
func textOnBg(bg color.Color, capability panelcap.Capability) color.Color {
	if !capability.Mono() {
		return colText
	}
	r, g, b, _ := bg.RGBA()
	// Weighted-luma threshold must match driver.MonoThreshold, which the 1-bit
	// drivers use.
	luma := (299*r + 587*g + 114*b) / 1000
	if luma > 0x3000 {
		return colBlack // dark pixels readable on bright/white background
	}
	return colText // white pixels readable on dark background
}

// Ensure RegionRenderer satisfies region.Renderer at compile time.
var _ region.Renderer = (*RegionRenderer)(nil)
