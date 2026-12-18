package styles

import (
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// buildPortraitAvgThermoStyle renders a thermometer (see thermometerView) for
// the arithmetic mean temperature across all zones, scaled to the configured
// thresholds.
// It is the shared BuildFn used by per-resolution styles that want the avg-thermo layout.
func buildPortraitAvgThermoStyle(v source.View, ctx style.StyleContext, d def) style.ViewData {
	if len(v.Zones) == 0 {
		return modekit.Message(ctx, "no thermal data")
	}
	avgTemp := 0.0
	for _, z := range v.Zones {
		avgTemp += z.TempC
	}
	avgTemp /= float64(len(v.Zones))
	return thermometerView(ctx, avgTemp, float64(v.WarnThreshold), float64(v.CritThreshold), v.Unit, "portrait-avg-thermo")
}
