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
func buildDetailStyle(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return guarded(ctx, v, buildDetail)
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
func buildDetail(v source.View, ctx style.StyleContext) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: thermalPaddingPct})

	isColor := v.FGColor != "none"
	nativeFG := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	wOx, _ := bridge.ContentOrigin()
	ox := int(wOx) // world pixels
	width := bridge.AvailableContentWidth()
	height := bridge.AvailableContentHeight()

	primary := v.Zones[0]
	for _, z := range v.Zones[1:] {
		if z.TempC > primary.TempC || (z.TempC == primary.TempC && z.ZoneID < primary.ZoneID) {
			primary = z
		}
	}

	ec := effectiveCritical(primary, float64(v.CritThreshold))
	sev := severity(primary.TempC, float64(v.WarnThreshold), ec)

	labelColor := resolveAccentForLabel(v.FGColor, isColor, sev, nativeFG)
	tempColor := resolveAccentForTemp(v.FGColor, isColor, sev, nativeFG)
	sparkFG := resolveAccentForBar(v.FGColor, isColor, sev, nativeFG)

	history := source.GetHistory(primary.ZoneID)
	minTemp, maxTemp := computeMinMax(history)

	var vd style.ViewData
	var ln lines

	ln.add(primary.Label, labelColor)

	tempStr := formatTemp(primary.TempC, v.Unit)
	if sev == 2 {
		tempStr += blinkIndicator
	}
	ln.add(tempStr, tempColor)

	ln.add(fmt.Sprintf("Lo:%s Hi:%s", formatTemp(minTemp, v.Unit), formatTemp(maxTemp, v.Unit)), tempColor)

	sparkRows := 0
	switch {
	case height >= 128:
		sparkRows = 2
	case height >= 64:
		sparkRows = 1
	}
	sparkRow := len(ln.text)
	for i := 0; i < sparkRows; i++ {
		ln.add("", tempColor) // sparkline slot
	}
	if sparkRows > 0 {
		for _, tp := range primary.TripPoints {
			ln.add(fmt.Sprintf("%s: %s", tp.Type, formatTemp(tp.TempC, v.Unit)), tempColor)
		}
	}

	block := fitTextBlock(ctx, bridge, ln.text, 0, tiercatalog.TierHuge, blockCentered)
	rows := block.emit(&vd, ln)

	// Draw the sparkline over however many of its slot rows survived the fit.
	shown := rows - sparkRow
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
