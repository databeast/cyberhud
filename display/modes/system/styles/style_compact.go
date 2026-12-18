package styles

import (
	"image/color"

	"github.com/databeast/cyberhud/display/modes/system/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
)

// buildCompactStyle is the shared "compact" variant builder — the name tag.
//
// On a short strip (1-2 rows) it is a single dense "hostname: ip" line, the
// dignified label you would stick on the front of a rack unit. On a roomier
// panel the same one line stranded in the top-left reads as abandoned space, so
// compact instead presents a centred, accented two-line block (hostname above
// its primary address) that occupies the panel with intent. Emptiness, where it
// remains, is balanced around the block rather than dumped below it.
func buildCompactStyle(snapshot source.SystemSnapshot, ctx style.StyleContext, d def) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 0})
	isColor := isColorPanel(ctx)

	host := snapshot.Hostname
	ip := "(none)"
	if len(snapshot.IPs) > 0 {
		ip = snapshot.IPs[0]
	}

	m := ctx.DefaultMetrics()
	cw := bridge.AvailableContentWidth()
	visibleRows := bridge.MaxVisibleRows(m)

	// row sizes a row down from the default tier until its whole text fits the
	// width (never truncated — a clipped "myhost: 192.16…" is useless, and the
	// ellipsis would tofu on the bitmap fonts).
	row := func(s string, c color.Color) style.Row {
		m := ctx.Metrics(fitTier(ctx, s, cw))
		return style.Row{Text: s, Font: m, Height: m.RowHeight(), Color: pick(isColor, c, nil)}
	}

	// Short strip: one dense line.
	if visibleRows <= 2 {
		return style.ViewData{Text: style.TextBlock{Rows: []style.Row{row(host+": "+ip, defHostColor)}, Visible: 1}}
	}

	// Roomier panel: centred two-line block so the space reads as authored.
	rows := []style.Row{row(host, defHostColor), row(ip, defLabelColor)}
	blockH := rows[0].Height + rows[1].Height
	availH := bridge.AvailableContentHeight()
	offsetY := style.TTYY(0)
	if availH > blockH {
		offsetY = style.TTYY((availH - blockH) / 2)
	}
	return style.ViewData{Text: style.TextBlock{Rows: rows, OffsetY: offsetY, Visible: 2}}
}
