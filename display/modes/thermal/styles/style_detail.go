package styles

import (
	"fmt"
	"image/color"

	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/sparkline"
)

// buildDetailStyle renders a focused view of the hottest zone with label, temp, min/max, sparkline, and trip points.
// It is the shared BuildFn used by per-resolution styles that want the detail layout.
func buildDetailStyle(snapshot source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	if len(snapshot.Zones) == 0 {
		return style.ViewData{Items: []string{"no thermal data"}}
	}
	result := buildDetail(snapshot, pol, ctx)
	// Guard: ensure Items is never empty (renderer requires at least one row).
	if len(result.Items) == 0 || allEmptyItems(result.Items) {
		result.Items = []string{"thermal"}
	}
	return result
}

// buildDetail renders the "detail" style: a focused view of the hottest zone
// (lowest zone ID on a tie). Rows, top to bottom, cut from the bottom when the
// panel is short:
//   - zone label (accent color)
//   - current temperature (severity color)
//   - Lo/Hi observed range
//   - blank rows holding the history sparkline: two on panels at least 128px
//     tall, one below that, none under 64px
//   - one row per trip point
func buildDetail(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 5})

	isColor := pol.FGColor != "none"
	nativeFG := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	ox, _ := bridge.ContentOrigin()
	width := bridge.AvailableContentWidth()
	height := bridge.AvailableContentHeight()

	primary := snap.Zones[0]
	for _, z := range snap.Zones[1:] {
		if z.TempC > primary.TempC || (z.TempC == primary.TempC && z.ZoneID < primary.ZoneID) {
			primary = z
		}
	}

	ec := effectiveCritical(primary, float64(pol.CritThreshold))
	sev := severity(primary.TempC, float64(pol.WarnThreshold), ec)

	labelColor := resolveAccentForLabel(pol.FGColor, isColor, sev, nativeFG)
	tempColor := resolveAccentForTemp(pol.FGColor, isColor, sev, nativeFG)
	sparkFG := resolveAccentForBar(pol.FGColor, isColor, sev, nativeFG)

	history := source.GetHistory(primary.ZoneID)
	minTemp, maxTemp := computeMinMax(history)

	vd := style.ViewData{PaddingPct: 5}

	vd.Items = append(vd.Items, primary.Label)
	vd.Colors = append(vd.Colors, labelColor)

	tempStr := formatTemp(primary.TempC, pol.Unit)
	if sev == 2 {
		tempStr += blinkIndicator
	}
	vd.Items = append(vd.Items, tempStr)
	vd.Colors = append(vd.Colors, tempColor)

	vd.Items = append(vd.Items, fmt.Sprintf("Lo:%s Hi:%s", formatTemp(minTemp, pol.Unit), formatTemp(maxTemp, pol.Unit)))
	vd.Colors = append(vd.Colors, tempColor)

	sparkRows := 0
	switch {
	case height >= 128:
		sparkRows = 2
	case height >= 64:
		sparkRows = 1
	}
	sparkRow := len(vd.Items)
	for i := 0; i < sparkRows; i++ {
		vd.Items = append(vd.Items, "") // sparkline slot
		vd.Colors = append(vd.Colors, tempColor)
	}
	if sparkRows > 0 {
		for _, tp := range primary.TripPoints {
			vd.Items = append(vd.Items, fmt.Sprintf("%s: %s", tp.Type, formatTemp(tp.TempC, pol.Unit)))
			vd.Colors = append(vd.Colors, tempColor)
		}
	}

	block := fitTextBlock(ctx, bridge, vd.Items, 0, tiercatalog.TierHuge, blockCentered)
	block.apply(&vd)

	// Draw the sparkline over however many of its slot rows survived the fit.
	shown := len(vd.Items) - sparkRow
	if shown > sparkRows {
		shown = sparkRows
	}
	if shown > 0 {
		if spark := sparkline.Render(sparkline.Config{
			Data:       normalizeSparkline(history, ec),
			Style:      sparkline.Line,
			Bounds:     block.rowRect(sparkRow, shown, ox, ox+width),
			Foreground: sparkFG,
		}); spark != nil {
			spark.Label = "thermal-detail-sparkline"
			vd.Sprites = append(vd.Sprites, *spark)
		}
	}
	return vd
}
