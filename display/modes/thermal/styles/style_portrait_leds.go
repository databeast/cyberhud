package styles

import (
	"fmt"
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/widgets/led"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
)

// buildPortraitLEDsStyle renders a vertical column of LED indicators, one per thermal
// zone, on portrait side panels.
// It is the shared BuildFn used by per-resolution styles that want the LEDs layout.
func buildPortraitLEDsStyle(v source.View, ctx style.StyleContext, d def) style.ViewData {
	if len(v.Zones) == 0 {
		return modekit.Message(ctx, "no thermal data")
	}

	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: thermalPaddingPct})

	wOx, wOy := bridge.ContentOrigin()
	ox, oy := int(wOx), int(wOy) // world pixels
	width := bridge.AvailableContentWidth()
	height := bridge.AvailableContentHeight()

	// Zone truncation: each LED needs at least 16px of vertical space.
	maxZones := height / 16
	if maxZones < 1 {
		maxZones = 1
	}

	zones := v.Zones
	if len(zones) > maxZones {
		zones = zones[:maxZones]
	}

	// Even spacing: distribute LEDs vertically across the content height.
	perLEDSpacing := height / len(zones)
	if perLEDSpacing < 1 {
		perLEDSpacing = 1
	}

	// Sprite-only view: no text rows.
	var vd style.ViewData
	names := source.ShortNames(zones)

	for i, z := range zones {
		ec := effectiveCritical(z, float64(v.CritThreshold))
		sev := severity(z.TempC, float64(v.WarnThreshold), ec)
		sevColor := severityColorRGBA(sev)

		diameter := portraitLEDDiameter(width, perLEDSpacing)

		// Center LED horizontally within the content area.
		ledX := ox + (width-diameter)/2
		if ledX < ox {
			ledX = ox
		}

		// Position LED vertically with even spacing, centered within its slot.
		slotY := oy + i*perLEDSpacing
		ledY := slotY + (perLEDSpacing-diameter)/2
		if ledY < slotY {
			ledY = slotY
		}

		ledResult := led.Render(led.Config{
			Shape:       led.Circle,
			State:       led.On,
			Brightness:  -1.0,
			Diameter:    diameter,
			Bounds:      image.Rectangle{Min: image.Pt(ledX, ledY)},
			Foreground:  sevColor,
			GlowEnabled: true,
		})
		if ledResult != nil {
			ledResult.Label = fmt.Sprintf("portrait-led-zone-%d", i)
			vd.Sprites = append(vd.Sprites, *ledResult)
		}

		// Zone name, centered on the LED in dark text so it reads against
		// any lit severity color.
		body := image.Rect(ledX, ledY, ledX+diameter, ledY+diameter)
		// The name gets 80% of the LED's width and half its height.
		if face := textsprite.Fit(ctx.Catalog(), "spleen", names[i], image.Pt(diameter*8/10, diameter/2)); face != nil {
			if label := textlabel.Render(textlabel.Config{
				Text:       names[i],
				Bounds:     body,
				Font:       face,
				Alignment:  textlabel.Center,
				Foreground: ledNameColor,
			}); label != nil {
				label.Label = fmt.Sprintf("portrait-led-name-%d", i)
				vd.Sprites = append(vd.Sprites, *label)
			}
		}
	}

	return vd
}

// ledNameColor is the zone name drawn on a lit LED.
var ledNameColor = color.RGBA{R: 0, G: 0, B: 0, A: 255}

func portraitLEDDiameter(width, slotSpacing int) int {
	maxBodyWidth := width
	if slotSpacing < maxBodyWidth {
		maxBodyWidth = slotSpacing
	}
	if maxBodyWidth <= 0 {
		return 3
	}

	// The LED's glow expands roughly 30% beyond the body radius on each side,
	// so the body diameter must stay under roughly 77% of the available slot.
	maxForGlow := maxBodyWidth * 10 / 13
	if maxForGlow < 3 {
		maxForGlow = maxBodyWidth
	}

	diameter := maxBodyWidth - 4
	if diameter > maxForGlow {
		diameter = maxForGlow
	}
	if diameter < 3 {
		diameter = 3
	}

	// Preserve the original readability preference when the slot is large enough
	// to accommodate 8px LEDs without exceeding the glow-safe footprint.
	if maxBodyWidth >= 8 && maxForGlow >= 8 && diameter < 8 {
		diameter = 8
	}
	if diameter > maxForGlow {
		diameter = maxForGlow
	}
	if diameter > maxBodyWidth {
		diameter = maxBodyWidth
	}
	if diameter < 3 {
		diameter = 3
	}
	return diameter
}
