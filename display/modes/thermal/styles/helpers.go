package styles

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// guarded runs a layout on a view with readings. With no zones it shows "no
// thermal data"; a layout that draws neither text nor a sprite shows
// "thermal", so the panel is never blank.
func guarded(ctx style.StyleContext, v source.View, build func(source.View, style.StyleContext) style.ViewData) style.ViewData {
	if len(v.Zones) == 0 {
		return modekit.Message(ctx, "no thermal data")
	}
	vd := build(v, ctx)
	if len(vd.Sprites) == 0 && modekit.BlankText(vd) {
		vd.Text = modekit.Message(ctx, "thermal").Text
	}
	return vd
}

func toFahrenheit(celsius float64) float64 {
	return celsius*9.0/5.0 + 32.0
}

func formatTemp(celsius float64, unit source.TempUnit) string {
	if unit == source.Fahrenheit {
		return fmt.Sprintf("%.1fF", toFahrenheit(celsius))
	}
	return fmt.Sprintf("%.1fC", celsius)
}

func severity(tempC, warnThreshold, effectiveCrit float64) int {
	if tempC >= effectiveCrit {
		return 2
	}
	if tempC >= warnThreshold {
		return 1
	}
	return 0
}

func effectiveCritical(zone source.ZoneReading, configCrit float64) float64 {
	kernelCrit := 0.0
	found := false
	for _, tp := range zone.TripPoints {
		if strings.ToLower(tp.Type) == "critical" {
			if !found || tp.TempC < kernelCrit {
				kernelCrit = tp.TempC
				found = true
			}
		}
	}
	if found && kernelCrit < configCrit {
		if kernelCrit == 0 && configCrit == 0 {
			return 100.0
		}
		return kernelCrit
	}
	if configCrit == 0 && !found {
		return 100.0
	}
	if configCrit == 0 && found {
		return kernelCrit
	}
	return configCrit
}

func severityColor(level int) color.Color {
	return severityColorRGBA(level)
}

func severityColorRGBA(level int) color.RGBA {
	switch level {
	case 1:
		return color.RGBA{R: 255, G: 255, B: 0, A: 255}
	case 2:
		return color.RGBA{R: 255, G: 0, B: 0, A: 255}
	default:
		return color.RGBA{R: 0, G: 255, B: 0, A: 255}
	}
}

func accentColor(name source.FGColor) color.RGBA {
	switch name {
	case "cyan":
		return color.RGBA{R: 0, G: 255, B: 255, A: 255}
	case "green":
		return color.RGBA{R: 0, G: 200, B: 0, A: 255}
	case "amber":
		return color.RGBA{R: 255, G: 191, B: 0, A: 255}
	case "red":
		return color.RGBA{R: 255, G: 0, B: 0, A: 255}
	case "white":
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	default:
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
}

func resolveAccentForLabel(accent source.FGColor, isColor bool, severityLevel int, nativeFG color.RGBA) color.RGBA {
	if !isColor {
		return nativeFG
	}
	switch accent {
	case source.FGThermal:
		return severityColorRGBA(severityLevel)
	case source.FGNone:
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	default:
		return accentColor(accent)
	}
}

func resolveAccentForTemp(accent source.FGColor, isColor bool, severityLevel int, nativeFG color.RGBA) color.RGBA {
	if !isColor {
		return nativeFG
	}
	if accent == source.FGNone {
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
	return severityColorRGBA(severityLevel)
}

func resolveAccentForBar(accent source.FGColor, isColor bool, severityLevel int, nativeFG color.RGBA) color.RGBA {
	if !isColor {
		return nativeFG
	}
	return severityColorRGBA(severityLevel)
}

// blinkIndicator is appended to critical temperature text. It is ASCII: the
// panel bitmap fonts carry no other glyphs.
const blinkIndicator = " !"

// fillProportion computes current_temp / effective_critical clamped to [0.0, 1.0].
// Returns 0.0 when effectiveCrit is zero or negative (avoids division by zero).
func fillProportion(tempC, effectiveCrit float64) float64 {
	if effectiveCrit <= 0 {
		return 0.0
	}
	ratio := tempC / effectiveCrit
	if ratio < 0 {
		return 0.0
	}
	if ratio > 1.0 {
		return 1.0
	}
	return ratio
}

// normalizeSparkline normalizes history samples relative to effective critical,
// clamping each value to [0.0, 1.0]. If effectiveCrit is 0, all values are 0.0.
func normalizeSparkline(history []float64, effectiveCrit float64) []float64 {
	result := make([]float64, len(history))
	if effectiveCrit <= 0 {
		return result
	}
	for i, v := range history {
		ratio := v / effectiveCrit
		if ratio < 0 {
			ratio = 0.0
		}
		if ratio > 1.0 {
			ratio = 1.0
		}
		result[i] = ratio
	}
	return result
}

// computeMinMax returns the minimum and maximum non-zero values from a history slice.
// If all values are zero, returns (0.0, 0.0).
func computeMinMax(history []float64) (min, max float64) {
	first := true
	for _, v := range history {
		if v == 0 {
			continue
		}
		if first {
			min = v
			max = v
			first = false
			continue
		}
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return min, max
}

// colorToRGBA converts a color.Color to color.RGBA for use with widget configs.
func colorToRGBA(c color.Color) color.RGBA {
	if c == nil {
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
	if rgba, ok := c.(color.RGBA); ok {
		return rgba
	}
	r, g, b, a := c.RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}
