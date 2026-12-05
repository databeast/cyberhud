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
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/display/widgets/sparkline"
)

// buildCompactStyle is a compact dashboard layout designed for small panels
// such as the Waveshare 1.3" 128x64 OLED.
//
// Layout, top to bottom, cut from the bottom when the panel is short:
//   - hottest zone label + current temperature
//   - a blank row holding the hottest zone's history sparkline
//   - Lo/Hi observed range for the hottest zone
//   - one row per other zone: label initial + temperature + progress bar
//
// It is the layout engine of the -compact variant styles.
func buildCompactStyle(snapshot source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	if len(snapshot.Zones) == 0 {
		return style.ViewData{Items: []string{"no thermal data"}}
	}
	result := buildCompact(snapshot, pol, ctx)
	if len(result.Items) == 0 || allEmptyItems(result.Items) {
		result.Items = []string{"thermal"}
	}
	return result
}

func buildCompact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 5})

	isColor := pol.FGColor != "none"
	nativeFG := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	ox, _ := bridge.ContentOrigin()
	width := bridge.AvailableContentWidth()

	// Primary zone: highest temp, lowest ID on tie.
	primary := snap.Zones[0]
	for _, z := range snap.Zones[1:] {
		if z.TempC > primary.TempC || (z.TempC == primary.TempC && z.ZoneID < primary.ZoneID) {
			primary = z
		}
	}

	ec := effectiveCritical(primary, float64(pol.CritThreshold))
	sev := severity(primary.TempC, float64(pol.WarnThreshold), ec)
	tempColor := resolveAccentForTemp(pol.FGColor, isColor, sev, nativeFG)
	labelColor := resolveAccentForLabel(pol.FGColor, isColor, sev, nativeFG)
	sparkFG := resolveAccentForBar(pol.FGColor, isColor, sev, nativeFG)

	history := source.GetHistory(primary.ZoneID)
	minTemp, maxTemp := computeMinMax(history)

	vd := style.ViewData{PaddingPct: 5}

	tempStr := formatTemp(primary.TempC, pol.Unit)
	if sev == 2 {
		tempStr += blinkIndicator
	}
	vd.Items = append(vd.Items, fmt.Sprintf("%s %s", primary.Label, tempStr))
	vd.Colors = append(vd.Colors, tempColor)

	const sparkRow = 1
	vd.Items = append(vd.Items, "") // sparkline slot
	vd.Colors = append(vd.Colors, tempColor)

	vd.Items = append(vd.Items, fmt.Sprintf("Lo:%s Hi:%s", formatTemp(minTemp, pol.Unit), formatTemp(maxTemp, pol.Unit)))
	vd.Colors = append(vd.Colors, labelColor)

	// Other zones, each with an inline bar.
	firstZoneRow := len(vd.Items)
	type zoneBar struct {
		fill float64
		fg   color.RGBA
	}
	var bars []zoneBar
	var zoneTexts []string
	for _, z := range snap.Zones {
		if z.ZoneID == primary.ZoneID {
			continue
		}
		zec := effectiveCritical(z, float64(pol.CritThreshold))
		zsev := severity(z.TempC, float64(pol.WarnThreshold), zec)
		abbr := "?"
		if z.Label != "" {
			if r, _ := utf8.DecodeRuneInString(z.Label); r != utf8.RuneError {
				abbr = string(unicode.ToLower(r))
			}
		}
		text := fmt.Sprintf("%s %s", abbr, formatTemp(z.TempC, pol.Unit))
		vd.Items = append(vd.Items, text)
		vd.Colors = append(vd.Colors, resolveAccentForLabel(pol.FGColor, isColor, zsev, nativeFG))
		zoneTexts = append(zoneTexts, text)
		bars = append(bars, zoneBar{
			fill: fillProportion(z.TempC, zec),
			fg:   resolveAccentForBar(pol.FGColor, isColor, zsev, nativeFG),
		})
	}

	// The zone rows keep a quarter of the width for their bars; measure the
	// header rows against the full width and the zone rows against the rest.
	block := fitTextBlock(ctx, bridge, vd.Items[:firstZoneRow], 0, tiercatalog.TierHuge, blockCentered)
	if len(zoneTexts) > 0 {
		withZones := fitTextBlock(ctx, bridge, vd.Items, width/4, block.tier, blockCentered)
		if withZones.rows > firstZoneRow {
			block = withZones
		}
	}
	block.apply(&vd)

	if sparkRow < len(vd.Items) {
		if spark := sparkline.Render(sparkline.Config{
			Data:       normalizeSparkline(history, ec),
			Style:      sparkline.Line,
			Bounds:     block.rowRect(sparkRow, 1, ox, ox+width),
			Foreground: sparkFG,
		}); spark != nil {
			spark.Label = "thermal-compact-sparkline"
			vd.Sprites = append(vd.Sprites, *spark)
		}
	}

	barX := block.inlineX(block.longestText(zoneTexts))
	var barBG color.RGBA
	if isColor {
		barBG = color.RGBA{R: 40, G: 40, B: 40, A: 255}
	}
	for i, b := range bars {
		row := firstZoneRow + i
		if row >= len(vd.Items) {
			break
		}
		bounds := block.rowRect(row, 1, barX, ox+width)
		if bounds.Dx() < 1 {
			continue
		}
		if bar := progressbar.Render(progressbar.Config{
			Style:      progressbar.Linear,
			Value:      b.fill,
			Bounds:     bounds,
			Foreground: b.fg,
			Background: barBG,
		}); bar != nil {
			bar.Label = fmt.Sprintf("thermal-compact-zone-%d", i)
			vd.Sprites = append(vd.Sprites, *bar)
		}
	}
	return vd
}
