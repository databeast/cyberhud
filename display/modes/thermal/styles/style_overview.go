package styles

import (
	"fmt"
	"image/color"

	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
)

// buildOverviewStyle renders one row per zone with label, formatted temperature, and progress bar.
// It is the shared BuildFn used by per-resolution styles that want the overview layout.
func buildOverviewStyle(snapshot source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	if len(snapshot.Zones) == 0 {
		return style.ViewData{Items: []string{"no thermal data"}}
	}
	result := buildOverview(snapshot, pol, ctx)
	// Guard: ensure Items is never empty (renderer requires at least one row).
	if len(result.Items) == 0 || allEmptyItems(result.Items) {
		result.Items = []string{"thermal"}
	}
	return result
}

// buildOverview renders the "overview" style: one row per zone, ordered by
// zone ID, with the label and temperature as text and a progress bar sprite
// filling the rest of the row. The bars start at a common column so they line
// up. Rows are truncated to what fits the panel.
func buildOverview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 5})
	ox, _ := bridge.ContentOrigin()
	width := bridge.AvailableContentWidth()

	isColor := pol.FGColor != "none"
	nativeFG := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	var barBG color.RGBA
	if isColor {
		barBG = color.RGBA{R: 40, G: 40, B: 40, A: 255}
	}

	vd := style.ViewData{PaddingPct: 5}
	type zoneBar struct {
		fill float64
		fg   color.RGBA
	}
	var bars []zoneBar
	for _, z := range snap.Zones {
		ec := effectiveCritical(z, float64(pol.CritThreshold))
		sev := severity(z.TempC, float64(pol.WarnThreshold), ec)
		tempStr := formatTemp(z.TempC, pol.Unit)
		if sev == 2 {
			tempStr += blinkIndicator
		}
		vd.Items = append(vd.Items, fmt.Sprintf("%s %s", z.Label, tempStr))
		vd.Colors = append(vd.Colors, resolveAccentForLabel(pol.FGColor, isColor, sev, nativeFG))
		bars = append(bars, zoneBar{
			fill: fillProportion(z.TempC, ec),
			fg:   resolveAccentForBar(pol.FGColor, isColor, sev, nativeFG),
		})
	}

	// Each row keeps a quarter of the width for its bar.
	block := fitTextBlock(ctx, bridge, vd.Items, width/4, tiercatalog.TierHuge, blockCentered)
	block.apply(&vd)

	barX := block.inlineX(block.longestText(vd.Items))
	for i := range vd.Items {
		bounds := block.rowRect(i, 1, barX, ox+width)
		if bounds.Dx() < 1 {
			continue
		}
		if bar := progressbar.Render(progressbar.Config{
			Style:      progressbar.Linear,
			Value:      bars[i].fill,
			Bounds:     bounds,
			Foreground: bars[i].fg,
			Background: barBG,
		}); bar != nil {
			bar.Label = fmt.Sprintf("thermal-overview-bar-%d", i)
			vd.Sprites = append(vd.Sprites, *bar)
		}
	}
	return vd
}

func uniformRowHeights(count, rowHeight int) []int {
	if count <= 0 || rowHeight <= 0 {
		return nil
	}
	heights := make([]int, count)
	for i := range heights {
		heights[i] = rowHeight
	}
	return heights
}
