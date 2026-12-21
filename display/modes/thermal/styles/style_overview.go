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
func buildOverviewStyle(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return guarded(ctx, v, buildOverview)
}

// buildOverview renders the "overview" style: one row per zone, ordered by
// zone ID, with the label and temperature as text and a progress bar sprite
// filling the rest of the row. The bars start at a common column so they line
// up. Rows are truncated to what fits the panel.
func buildOverview(v source.View, ctx style.StyleContext) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: thermalPaddingPct})
	wOx, _ := bridge.ContentOrigin()
	ox := int(wOx) // world pixels
	width := bridge.AvailableContentWidth()

	isColor := v.FGColor != "none"
	nativeFG := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	var barBG color.RGBA
	if isColor {
		barBG = color.RGBA{R: 40, G: 40, B: 40, A: 255}
	}

	var vd style.ViewData
	var ln lines
	type zoneBar struct {
		fill float64
		fg   color.RGBA
	}
	var bars []zoneBar
	for _, z := range v.Zones {
		ec := effectiveCritical(z, float64(v.CritThreshold))
		sev := severity(z.TempC, float64(v.WarnThreshold), ec)
		tempStr := formatTemp(z.TempC, v.Unit)
		if sev == 2 {
			tempStr += blinkIndicator
		}
		ln.add(fmt.Sprintf("%s %s", z.Label, tempStr), resolveAccentForLabel(v.FGColor, isColor, sev, nativeFG))
		bars = append(bars, zoneBar{
			fill: fillProportion(z.TempC, ec),
			fg:   resolveAccentForBar(v.FGColor, isColor, sev, nativeFG),
		})
	}

	// Each row keeps a quarter of the width for its bar.
	block := fitTextBlock(ctx, bridge, ln.text, width/4, tiercatalog.TierHuge, blockCentered)
	shown := block.emit(&vd, ln)

	barX := block.inlineX(block.longestText(ln.text[:shown]))
	for i := range shown {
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
