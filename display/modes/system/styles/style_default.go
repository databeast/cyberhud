package styles

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/modes/system/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
)

var (
	// defHostColor accents the hostname line — the single most identifying fact,
	// given prominence through color on capable panels.
	defHostColor = color.RGBA{R: 90, G: 200, B: 255, A: 255}
	// defHealthyColor / defProblemColor color the whole card by health so the
	// verdict reads at a glance (not just via a tiny corner glyph).
	defHealthyColor = color.RGBA{R: 0, G: 200, B: 0, A: 255}
	defProblemColor = color.RGBA{R: 230, G: 70, B: 40, A: 255}
	// defLabelColor dims the "Host:/OS:/IP:" labels so the values stand out.
	defLabelColor = color.RGBA{R: 150, G: 150, B: 150, A: 255}
	defValueColor = color.RGBA{R: 235, G: 235, B: 235, A: 255}
)

// buildDefaultStyle is the shared "default" variant builder — the identity
// card: hostname (accented), OS/arch, uptime, network addresses, anchored by a
// health verdict the eye lands on first. On color panels the hostname is
// tinted and the whole card leans healthy-green / problem-red; on mono/grayscale
// it falls back to plain bright text plus the status glyph.
func buildDefaultStyle(snapshot source.SystemSnapshot, ctx style.StyleContext, d def) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 0})
	isColor := isColorPanel(ctx)

	allDataOK := snapshot.Hostname != "unknown" && snapshot.Uptime != "n/a" && len(snapshot.IPs) > 0

	cw := bridge.AvailableContentWidth()

	type row struct {
		text string
		col  color.Color
	}
	healthCol := defHealthyColor
	if !allDataOK {
		healthCol = defProblemColor
	}

	rows := []row{
		{snapshot.Hostname, pick(isColor, defHostColor, nil)},
		{"OS: " + snapshot.OSArch, pick(isColor, defValueColor, nil)},
		{"Up: " + snapshot.Uptime, pick(isColor, healthCol, nil)},
	}
	if len(snapshot.IPs) == 0 {
		rows = append(rows, row{"IP: (none)", pick(isColor, defProblemColor, nil)})
	} else {
		for _, ip := range snapshot.IPs {
			rows = append(rows, row{ip, pick(isColor, defLabelColor, nil)})
		}
	}

	// Each row keeps its whole text and is sized DOWN (from the default tier) to
	// fit the width, rather than truncated to a clipped value. FitTier's floor is
	// the smallest catalog tier; a value too long even there hard-clips at the
	// edge — never an ellipsis (the bitmap fonts render U+2026 as tofu). Rows
	// stack from the top-left; those below the panel's bottom are not shown.
	out := make([]style.Row, len(rows))
	used, visible := 0, 0
	for i, r := range rows {
		m := ctx.Metrics(fitTier(ctx, r.text, cw))
		out[i] = style.Row{Text: r.text, Font: m, Height: m.RowHeight(), Color: r.col}
		if used += m.RowHeight(); used <= bridge.AvailableContentHeight() {
			visible++
		}
	}

	// Status glyph, top-right — a secondary cue reinforcing the health verdict
	// (primary cue on color panels is the tinted uptime line; on mono it is the
	// glyph alone).
	var sprites []widgets.Sprite
	if snapshot.GetIcon != nil {
		iconName := "check"
		if !allDataOK {
			iconName = "error"
		}
		if img, ok := snapshot.GetIcon(iconName); ok && img != nil {
			iconSize := 8
			spriteX := bridge.TopRightAnchorX(iconSize)
			_, wOy := bridge.ContentOrigin()
			oy := int(wOy) // world pixels
			sprites = append(sprites, widgets.Sprite{
				Image: img,
				Place: widgets.At(image.Point{X: int(spriteX), Y: oy}),
				Label: "status-" + iconName,
			})
		}
	}

	return style.ViewData{Text: style.TextBlock{Rows: out, Visible: max(visible, 1)}, Sprites: sprites}
}

// fitTier is the largest tier, from the default down, at which text fits
// width, or the smallest tier when none does.
func fitTier(ctx style.StyleContext, text string, width int) tiercatalog.Tier {
	tier, ok := ctx.FitTier(text, width, tiercatalog.TierNormal)
	if !ok {
		if all := ctx.FontCatalog().Tiers(); len(all) > 0 {
			tier = all[0]
		}
	}
	return tier
}

// pick returns a when cond, else b. Used to drop per-row colors on mono panels.
func pick(cond bool, a, b color.Color) color.Color {
	if cond {
		return a
	}
	return b
}
