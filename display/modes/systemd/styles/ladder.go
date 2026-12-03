package styles

import (
	"image"
	"image/color"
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

// footerWidth is the widest the footer gets ("T+999.9s", "UP 99.9s"), reserved
// so the block's size does not change as the counter ticks.
const footerWidth = 9

var (
	ladderDone    = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	ladderPending = color.RGBA{0x60, 0x60, 0x60, 0xFF}
	ladderFailed  = color.RGBA{0xFF, 0x30, 0x30, 0xFF}
)

// ladderBuild places the resolved boot-ladder frame: one row per rung, a blank
// spacer, then the footer. Every string and fade arrives settled in snap.Frame;
// this only sizes, positions and colors.
//
// The block is left-aligned as a unit (centered by its widest row) so the rung
// markers stack in a column, and sized against the final text width: decrypt
// keeps every label at its final length, so nothing shifts while it resolves.
func ladderBuild(snap source.Snapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	bridge := ctx.Layout(0)
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		return style.ViewData{Items: []string{"(no data)"}}
	}
	f := snap.Frame

	rows := make([]source.FrameRow, 0, len(f.Rows)+2)
	rows = append(rows, f.Rows...)
	rows = append(rows, source.FrameRow{}, f.Footer)

	widest := footerWidth
	for _, r := range f.Rows {
		widest = max(widest, len([]rune(r.Text)))
	}
	probe := make([]rune, widest)
	for i := range probe {
		probe[i] = 'M'
	}
	tier := ctx.FitTierOrSmallest(string(probe), bridge.AvailableContentWidth(), tiercatalog.TierLarge)
	m := ctx.Metrics(tier)

	inputs := make([]layout.RowInput, len(rows))
	for i := range rows {
		inputs[i] = layout.RowInput{TextLen: widest, Font: m}
	}
	result := bridge.LayoutRows(inputs)
	x := bridge.CenterX(widest, m)

	accent := resolveBootAccent(pol.ColorAccent, false)
	items := make([]string, len(rows))
	colors := make([]color.Color, len(rows))
	fades := make([]texteffect.Fade, len(rows))
	tiers := make([]tiercatalog.Tier, len(rows))
	offsets := make([]style.TTYX, len(rows))
	for i, r := range rows {
		items[i] = r.Text
		fades[i] = r.Fade
		tiers[i] = tier
		offsets[i] = x
		colors[i] = rowColor(r.State, accent)
	}
	footer := len(rows) - 1
	if f.Complete {
		colors[footer] = resolveBootAccent(pol.ColorAccent, true)
	}

	bands := rowBands(ctx, bridge, result, x, widest, tier, len(rows))
	sprites := append(ladderBackdrop(ctx, accent), ladderChrome(ctx, accent, f.ChromeRetract)...)
	// A counting row is drawn on odometer wheels instead of as row text.
	for i, r := range rows {
		if r.Count == nil {
			continue
		}
		items[i] = ""
		if s := countSprite(ctx, tier, bands[i], *r.Count, colors[i], r.Fade); s != nil {
			sprites = append(sprites, *s)
		}
	}
	sprites = append(sprites, ladderSweeps(ctx, rows, bands, f.PanelSweep)...)

	return style.ViewData{
		Items:        items,
		Colors:       colors,
		Fades:        fades,
		Tiers:        tiers,
		LineOffsets:  offsets,
		OffsetY:      result.OffsetY,
		RowHeights:   result.RowHeights,
		Spacing:      result.Spacing,
		VisibleCount: result.VisibleCount,
		Sprites:      sprites,
	}
}

// rowBands is each row's pixel rectangle on the panel: the width of the text
// block, the height the row solver gave it. It is the same geometry the
// renderer draws the rows at, so sprites placed in a band line up with text.
func rowBands(ctx style.StyleContext, bridge layout.LayoutCalculator, result layout.RowsResult,
	x style.TTYX, widest int, tier tiercatalog.Tier, n int) []image.Rectangle {
	ox, oy := bridge.ContentOrigin()
	y := oy + int(result.OffsetY)
	left := ox + int(x)
	right := left + widest*ctx.Entry(tier).GlyphAdvance
	bands := make([]image.Rectangle, n)
	for i := range bands {
		rh := 0
		if i < len(result.RowHeights) {
			rh = result.RowHeights[i]
		}
		bands[i] = image.Rect(left, y, right, y+rh)
		y += rh + result.Spacing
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

// sweepColor is the scanline head: a warm white that reads over amber and white text.
var sweepColor = color.RGBA{0xFF, 0xF0, 0xDC, 0xA0}

// ladderSweeps places the scanline passes from the animation frame: a pass
// left to right across each just-reached rung, sized to the text block, and a
// downward pass over the whole panel when boot completes.
func ladderSweeps(ctx style.StyleContext, rows []source.FrameRow, bands []image.Rectangle, panel texteffect.Progress) []widgets.Sprite {
	dissolve := ctx.Cap().FadeStyle() == texteffect.Dissolve
	var out []widgets.Sprite
	for i, r := range rows {
		band := bands[i]
		if s := sweep.Scanline(sweep.ScanlineConfig{
			Bounds:    band,
			Direction: sweep.Right,
			Thickness: 2,
			Trail:     band.Dx() / 3,
			Color:     sweepColor,
			Dissolve:  dissolve,
		}, r.Sweep); s != nil {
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

// ladderChrome is the corner brackets framing the panel, in a dimmed accent,
// breathing slowly. retract comes from the animation frame (entrance/outro).
func ladderChrome(ctx style.StyleContext, accent color.RGBA, retract texteffect.Progress) []widgets.Sprite {
	h := ctx.Hints()
	at := ctx.FrameTime()
	if !ctx.Cap().Fast() {
		at = time.Time{}
	}
	dim := color.RGBA{uint8(uint16(accent.R) * 3 / 4), uint8(uint16(accent.G) * 3 / 4), uint8(uint16(accent.B) * 3 / 4), 0xFF}
	b := greeble.Brackets(greeble.BracketsConfig{
		Bounds:    image.Rect(0, 0, h.PixelWidth, h.PixelHeight),
		Inset:     max(2, h.PixelWidth/60),
		Thickness: max(1, h.PixelWidth/120),
		Color:     dim,
		Breathe:   4 * time.Second,
		Retract:   retract,
	}, at)
	if b == nil {
		return nil
	}
	return []widgets.Sprite{*b}
}

// ladderBackdrop is the faint moving floor behind the ladder: a grid in the
// accent color drifting slowly down and right, and a sparse warm shimmer. Both
// are beneath the text (Z: -1). A slow panel gets the settled frame.
func ladderBackdrop(ctx style.StyleContext, accent color.RGBA) []widgets.Sprite {
	h := ctx.Hints()
	bounds := image.Rect(0, 0, h.PixelWidth, h.PixelHeight)
	at := ctx.FrameTime()
	if !ctx.Cap().Fast() {
		at = time.Time{}
	}
	dissolve := ctx.Cap().FadeStyle() == texteffect.Dissolve

	gridColor := accent
	gridColor.A = 46
	var out []widgets.Sprite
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
	if s := backdrop.Shimmer(backdrop.ShimmerConfig{
		Bounds:   bounds,
		Cell:     7,
		Density:  0.3,
		Color:    color.RGBA{0xFF, 0xE6, 0xC8, 0x90},
		Dissolve: dissolve,
		Seed:     0x5157,
	}, at); s != nil {
		out = append(out, *s)
	}
	return out
}

func rowColor(s source.StageState, accent color.RGBA) color.Color {
	switch s {
	case source.StageDone:
		return ladderDone
	case source.StageActive:
		return accent
	case source.StageFailed:
		return ladderFailed
	default:
		return ladderPending
	}
}
