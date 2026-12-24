package style

import (
	"image/color"

	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/ansitext"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// RowSpec is one text row a style asks for, before layout.
type RowSpec struct {
	Text string
	// Font is the face the row is measured and drawn with, from
	// ctx.Metrics(tier) (or fontpin.Pin). The zero value leaves the row to
	// the renderer's auto-fit, measured against the region's default face.
	Font layout.Metrics
	// Color is the row's colour; nil is the renderer's default.
	Color color.Color
	Fade  texteffect.Fade
	// Spans colour runs of Text individually; see Row.Spans.
	Spans []ansitext.Segment
	// MeasureLen is how many characters the row is centred as, for a row
	// whose width must not move as its text changes (a ticking counter
	// reserves its widest value); 0 is the text's own length.
	MeasureLen int
}

// Row is one laid-out text row: what it says, the one font it is measured
// and drawn with, and where it sits in the TTY block.
type Row struct {
	Text   string
	Font   layout.Metrics
	X      layout.TTYX
	Height int
	Color  color.Color
	Fade   texteffect.Fade
	// Spans colour runs of Text individually, for a row that carries colours
	// of its own (text that came in with ANSI codes). A run with a nil Color,
	// and any text no run covers, draws in Color.
	Spans []ansitext.Segment
}

// TextBlock is a style's laid-out text: its rows and the block geometry they
// were solved with. The renderer draws exactly this; it re-derives nothing.
type TextBlock struct {
	Rows    []Row
	OffsetY layout.TTYY
	Spacing int
	// Visible is how many rows fit the region; the renderer draws no more.
	Visible int
	// PaddingPct is the padding the block was solved with.
	PaddingPct int
}

// LayoutRows lays specs out as one block centred in the region at
// paddingPct: each row centred on its own width in its own font, the block
// centred vertically with the rows spaced to fill it, rows that do not fit
// dropped from the end.
func (ctx StyleContext) LayoutRows(paddingPct int, specs []RowSpec) TextBlock {
	bridge := ctx.Layout(paddingPct)
	inputs := make([]layout.RowInput, len(specs))
	for i, s := range specs {
		n := s.MeasureLen
		if n == 0 {
			n = len([]rune(s.Text))
		}
		m := s.Font
		if !m.Usable() {
			m = ctx.DefaultMetrics()
		}
		inputs[i] = layout.RowInput{TextLen: n, Font: m}
	}
	res := bridge.LayoutRows(inputs)
	b := TextBlock{
		Rows:       make([]Row, len(specs)),
		OffsetY:    res.OffsetY,
		Spacing:    res.Spacing,
		Visible:    res.VisibleCount,
		PaddingPct: paddingPct,
	}
	// A zero Font means the renderer's auto-fit only when no row names a
	// font; in a block that mixes them, the bare rows are the default face,
	// the face they were measured with.
	mixed := false
	for _, s := range specs {
		if s.Font.Usable() {
			mixed = true
			break
		}
	}
	for i, s := range specs {
		f := s.Font
		if mixed && !f.Usable() {
			f = ctx.DefaultMetrics()
		}
		b.Rows[i] = Row{Text: s.Text, Font: f, X: res.Offsets[i], Height: res.RowHeights[i], Color: s.Color, Fade: s.Fade, Spans: s.Spans}
	}
	return b
}

// AlignLeft starts every row at x instead of centring it.
func (b *TextBlock) AlignLeft(x layout.TTYX) {
	for i := range b.Rows {
		b.Rows[i].X = x
	}
}

// Pins are the reasons any row's font was pinned past the tier lookup
// (fontpin.Pin), in row order.
func (b TextBlock) Pins() []string {
	var out []string
	for _, r := range b.Rows {
		if why := r.Font.PinReason(); why != "" {
			out = append(out, why)
		}
	}
	return out
}
