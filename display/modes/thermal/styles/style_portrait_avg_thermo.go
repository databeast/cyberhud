package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// buildPortraitAvgThermoStyle renders a thermometer (see thermometerView) for
// the arithmetic mean temperature across all zones, scaled to the configured
// thresholds.
// It is the shared BuildFn used by per-resolution styles that want the avg-thermo layout.
func buildPortraitAvgThermoStyle(snapshot source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	if len(snapshot.Zones) == 0 {
		return style.ViewData{Items: []string{"no thermal data"}}
	}
	avgTemp := 0.0
	for _, z := range snapshot.Zones {
		avgTemp += z.TempC
	}
	avgTemp /= float64(len(snapshot.Zones))
	return thermometerView(ctx, avgTemp, float64(pol.WarnThreshold), float64(pol.CritThreshold), pol.Unit, "portrait-avg-thermo")
}
