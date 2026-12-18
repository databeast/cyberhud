package styles

// The launch engine: the tail of the process's output, one terminal row per
// line, filling the panel from the top. stdout is drawn in the default
// foreground; on color panels stderr and the mode's own status notes are tinted,
// elsewhere stderr lines carry a "! " prefix so they stay distinguishable.

import (
	"image/color"

	"github.com/databeast/cyberhud/display/modes/launch/source"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// Palette for tinted lines on color panels.
var (
	colorStderr = color.RGBA{R: 0xFF, G: 0x70, B: 0x70, A: 0xFF}
	colorStatus = color.RGBA{R: 0xFF, G: 0xC8, B: 0x40, A: 0xFF}
)

// stderrMark prefixes stderr lines on panels that cannot tint them.
const stderrMark = "! "

const (
	msgNoCommand = "(no command set)"
	msgWaiting   = "(waiting for output)"
	msgTooSmall  = "(too small)"
)

// launchTier is the font tier the output is set in.
const launchTier = tiercatalog.TierNormal

func buildTail(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	m := ctx.Metrics(launchTier)
	bridge := ctx.Layout(0)
	cw := bridge.AvailableContentWidth()
	budget := bridge.MaxVisibleRows(m)
	if !m.Usable() || cw <= 0 || budget <= 0 {
		return modekit.Message(ctx, msgTooSmall)
	}

	lines := snap.Lines
	if len(lines) > budget {
		lines = lines[len(lines)-budget:]
	}

	var items []string
	var colors []color.Color
	switch {
	case len(lines) > 0:
		for _, ln := range lines {
			text, col := d.render(ln)
			items = append(items, m.Clip(text, cw))
			colors = append(colors, col)
		}
	case snap.Command == "":
		items, colors = []string{msgNoCommand}, []color.Color{nil}
	default:
		items, colors = []string{msgWaiting}, []color.Color{nil}
	}

	wOx, _ := bridge.ContentOrigin()
	ox := int(wOx) // world pixels
	offsets := make([]style.TTYX, len(items))
	tiers := make([]tiercatalog.Tier, len(items))
	for i := range items {
		offsets[i] = style.TTYX(ox)
		tiers[i] = launchTier
	}
	rows := modekit.PlacedRows(ctx, items, colors, tiers, offsets)
	return style.ViewData{Text: style.TextBlock{Rows: rows, Visible: len(rows)}}
}

// render returns a line's row text and color for this style's panel class.
func (d def) render(ln source.Line) (string, color.Color) {
	if d.p.Color {
		switch ln.Kind {
		case source.KindErr:
			return ln.Text, colorStderr
		case source.KindStatus:
			return ln.Text, colorStatus
		}
		return ln.Text, nil
	}
	if ln.Kind == source.KindErr {
		return stderrMark + ln.Text, nil
	}
	return ln.Text, nil
}
