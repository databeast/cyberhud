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
func buildGraphStyle(snapshot source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	if len(snapshot.Zones) == 0 {
		return style.ViewData{Items: []string{"no thermal data"}}
	}
	result := buildGraph(snapshot, pol, ctx)
	// Guard: ensure Items is never empty (renderer requires at least one row).
	if len(result.Items) == 0 || allEmptyItems(result.Items) {
		result.Items = []string{"thermal"}
	}
	return result
}

// buildGraph renders the "graph" style: one row per zone with the label's
// first letter and the current temperature as text, and the zone's history
// sparkline filling the rest of the row. The sparklines start at a common
// column. Sparklines are suppressed when the content is under 64px wide.
//
// Color accent logic:
//   - Sparkline foreground = zone severity color via resolveAccentForBar
//   - Text color = zone severity color
func buildGraph(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	isColor := pol.FGColor != "none"
	nativeFG := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 5})
	ox, _ := bridge.ContentOrigin()
	width := bridge.AvailableContentWidth()
	showSparks := width >= 64

	vd := style.ViewData{PaddingPct: 5}
	var sparkData [][]float64
	var sparkFG []color.RGBA
	for _, z := range snap.Zones {
		ec := effectiveCritical(z, float64(pol.CritThreshold))
		sev := severity(z.TempC, float64(pol.WarnThreshold), ec)

		abbr := "?"
		if z.Label != "" {
			if r, _ := utf8.DecodeRuneInString(z.Label); r != utf8.RuneError {
				abbr = string(unicode.ToLower(r))
			}
		}
		vd.Items = append(vd.Items, fmt.Sprintf("%s %s", abbr, formatTemp(z.TempC, pol.Unit)))
		vd.Colors = append(vd.Colors, severityColor(sev))
		sparkData = append(sparkData, normalizeSparkline(source.GetHistory(z.ZoneID), ec))
		sparkFG = append(sparkFG, resolveAccentForBar(pol.FGColor, isColor, sev, nativeFG))
	}

	reserve := 0
	if showSparks {
		reserve = width / 3
	}
	block := fitTextBlock(ctx, bridge, vd.Items, reserve, tiercatalog.TierHuge, blockCentered)
	block.apply(&vd)
	if !showSparks {
		return vd
	}

	sparkX := block.inlineX(block.longestText(vd.Items))
	for i := range vd.Items {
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
