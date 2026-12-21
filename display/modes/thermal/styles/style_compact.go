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
func buildCompactStyle(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return guarded(ctx, v, buildCompact)
}

func buildCompact(v source.View, ctx style.StyleContext) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: thermalPaddingPct})

	isColor := v.FGColor != "none"
	nativeFG := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	wOx, _ := bridge.ContentOrigin()
	ox := int(wOx) // world pixels
	width := bridge.AvailableContentWidth()

	// Primary zone: highest temp, lowest ID on tie.
	primary := v.Zones[0]
	for _, z := range v.Zones[1:] {
		if z.TempC > primary.TempC || (z.TempC == primary.TempC && z.ZoneID < primary.ZoneID) {
			primary = z
		}
	}

	ec := effectiveCritical(primary, float64(v.CritThreshold))
	sev := severity(primary.TempC, float64(v.WarnThreshold), ec)
	tempColor := resolveAccentForTemp(v.FGColor, isColor, sev, nativeFG)
	labelColor := resolveAccentForLabel(v.FGColor, isColor, sev, nativeFG)
	sparkFG := resolveAccentForBar(v.FGColor, isColor, sev, nativeFG)

	history := source.GetHistory(primary.ZoneID)
	minTemp, maxTemp := computeMinMax(history)

	var vd style.ViewData
	var ln lines

	tempStr := formatTemp(primary.TempC, v.Unit)
	if sev == 2 {
		tempStr += blinkIndicator
	}
	ln.add(fmt.Sprintf("%s %s", primary.Label, tempStr), tempColor)

	const sparkRow = 1
	ln.add("", tempColor) // sparkline slot

	ln.add(fmt.Sprintf("Lo:%s Hi:%s", formatTemp(minTemp, v.Unit), formatTemp(maxTemp, v.Unit)), labelColor)

	// Other zones, each with an inline bar.
	firstZoneRow := len(ln.text)
	type zoneBar struct {
		fill float64
		fg   color.RGBA
	}
	var bars []zoneBar
	var zoneTexts []string
	for _, z := range v.Zones {
		if z.ZoneID == primary.ZoneID {
			continue
		}
		zec := effectiveCritical(z, float64(v.CritThreshold))
		zsev := severity(z.TempC, float64(v.WarnThreshold), zec)
		abbr := "?"
		if z.Label != "" {
			if r, _ := utf8.DecodeRuneInString(z.Label); r != utf8.RuneError {
				abbr = string(unicode.ToLower(r))
			}
		}
		text := fmt.Sprintf("%s %s", abbr, formatTemp(z.TempC, v.Unit))
		ln.add(text, resolveAccentForLabel(v.FGColor, isColor, zsev, nativeFG))
		zoneTexts = append(zoneTexts, text)
		bars = append(bars, zoneBar{
			fill: fillProportion(z.TempC, zec),
			fg:   resolveAccentForBar(v.FGColor, isColor, zsev, nativeFG),
		})
	}

	// The zone rows keep a quarter of the width for their bars; measure the
	// header rows against the full width and the zone rows against the rest.
	block := fitTextBlock(ctx, bridge, ln.text[:firstZoneRow], 0, tiercatalog.TierHuge, blockCentered)
	if len(zoneTexts) > 0 {
		withZones := fitTextBlock(ctx, bridge, ln.text, width/4, block.tier, blockCentered)
		if withZones.rows > firstZoneRow {
			block = withZones
		}
	}
	shown := block.emit(&vd, ln)

	if sparkRow < shown {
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
		if row >= shown {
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
