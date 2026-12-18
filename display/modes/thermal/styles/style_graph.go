package styles

import (
	"fmt"
	"image/color"
	"unicode"
	"unicode/utf8"

	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/sparkline"
)

// buildGraphStyle renders stacked sparklines for all zones with abbreviated labels and current temps.
// It is the shared BuildFn used by per-resolution styles that want the graph layout.
func buildGraphStyle(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return guarded(ctx, v, buildGraph)
}

// buildGraph renders the "graph" style: one row per zone with the label's
// first letter and the current temperature as text, and the zone's history
// sparkline filling the rest of the row. The sparklines start at a common
// column. Sparklines are suppressed when the content is under 64px wide.
//
// Color accent logic:
//   - Sparkline foreground = zone severity color via resolveAccentForBar
//   - Text color = zone severity color
func buildGraph(v source.View, ctx style.StyleContext) style.ViewData {
	isColor := v.FGColor != "none"
	nativeFG := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: thermalPaddingPct})
	wOx, _ := bridge.ContentOrigin()
	ox := int(wOx) // world pixels
	width := bridge.AvailableContentWidth()
	showSparks := width >= 64

	var vd style.ViewData
	var ln lines
	var sparkData [][]float64
	var sparkFG []color.RGBA
	for _, z := range v.Zones {
		ec := effectiveCritical(z, float64(v.CritThreshold))
		sev := severity(z.TempC, float64(v.WarnThreshold), ec)

		abbr := "?"
		if z.Label != "" {
			if r, _ := utf8.DecodeRuneInString(z.Label); r != utf8.RuneError {
				abbr = string(unicode.ToLower(r))
			}
		}
		ln.add(fmt.Sprintf("%s %s", abbr, formatTemp(z.TempC, v.Unit)), severityColor(sev))
		sparkData = append(sparkData, normalizeSparkline(source.GetHistory(z.ZoneID), ec))
		sparkFG = append(sparkFG, resolveAccentForBar(v.FGColor, isColor, sev, nativeFG))
	}

	reserve := 0
	if showSparks {
		reserve = width / 3
	}
	block := fitTextBlock(ctx, bridge, ln.text, reserve, tiercatalog.TierHuge, blockCentered)
	shown := block.emit(&vd, ln)
	if !showSparks {
		return vd
	}

	sparkX := block.inlineX(block.longestText(ln.text[:shown]))
	for i := range shown {
		bounds := block.rowRect(i, 1, sparkX, ox+width)
		if bounds.Dx() < 1 {
			continue
		}
		if spark := sparkline.Render(sparkline.Config{
			Data:       sparkData[i],
			Style:      sparkline.Line,
			Bounds:     bounds,
			Foreground: sparkFG[i],
		}); spark != nil {
			spark.Label = fmt.Sprintf("thermal-graph-spark-%d", i)
			vd.Sprites = append(vd.Sprites, *spark)
		}
	}
	return vd
}
