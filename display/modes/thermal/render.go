package thermal

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"

	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// buildView constructs a full style.ViewData for the thermal mode, using the current
// policy and the provided TextHints for adaptive layout.
func buildView(hints textlayout.TextHints) style.ViewData {
	pol := GetPolicy()
	snap := source.CurrentSnapshot()
	// Handle empty snapshot: if the sampling loop is active, show a brief
	// "Sampling..." message instead of the misleading "No thermal sensors found".
	// On a system that genuinely has no thermal zones, the loop will also produce
	// an empty snapshot, but we distinguish via loopState: if the loop is running,
	// we just haven't gotten data yet.
	if len(snap.Zones) == 0 {
		// If the loop is active, this is a transient startup state — sample inline.
		if fresh, ok := source.SampleActive(); ok {
			snap = fresh
			// Fall through to normal rendering below.
		} else {
			return modekit.Message(style.NewStyleContext(hints, style.NoDecor()), "Sampling...")
		}
	}

	// Dispatch to style-specific renderer.
	// Font selection is handled by the registry's tier-based resolution
	// (configured as spleen/TierNormal for thermal). We pass hints as-is.
	//
	// Adaptive layout: on space-constrained panels, auto-select minimal style
	// and suppress chrome (title/hint) to maximize useful content rows.
	rowsCtx := style.NewStyleContext(hints, style.NoDecor())
	totalRows := rowsCtx.Layout(0).MaxVisibleRows(rowsCtx.Metrics(tiercatalog.TierNormal))
	if totalRows <= 3 {
		pol.Substyle = "minimal"
	}

	// Registry-based dispatch: sub-style → alias → fitness.
	res := style.ResolveStyle(thermalRegistry, hints, "thermal", pol.Substyle)
	vd := res.Finish(res.Style.Build(source.ViewOf(snap, pol), res.Context(hints)))
	if vd.Text.OffsetY < 0 {
		vd.Text.OffsetY = 0
	}
	return vd
}

// toFahrenheit converts a Celsius temperature to Fahrenheit.
func toFahrenheit(celsius float64) float64 {
	return celsius*9.0/5.0 + 32.0
}

// formatTemp formats a temperature value with one decimal place and unit suffix.
// The celsius parameter is the temperature in Celsius; unit is "C" or "F".
func formatTemp(celsius float64, unit string) string {
	if unit == "F" {
		f := toFahrenheit(celsius)
		return fmt.Sprintf("%.1fF", f)
	}
	return fmt.Sprintf("%.1fC", celsius)
}

// severity returns the severity level for a temperature reading:
//
//	0 = normal (below warn threshold)
//	1 = warning (at or above warn, below effective critical)
//	2 = critical (at or above effective critical)
func severity(tempC, warnThreshold, effectiveCrit float64) int {
	if tempC >= effectiveCrit {
		return 2
	}
	if tempC >= warnThreshold {
		return 1
	}
	return 0
}

// effectiveCritical returns the effective critical threshold for a zone.
// It finds the lowest kernel "critical" trip point and returns min(configCrit, kernelCrit).
// If both are 0, returns 100.0 as a safe fallback.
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

// severityColor returns the color corresponding to a severity level:
//
//	0 → green (0, 255, 0)
//	1 → yellow (255, 255, 0)
//	2 → red (255, 0, 0)
func severityColor(level int) color.Color {
	switch level {
	case 1:
		return color.RGBA{R: 255, G: 255, B: 0, A: 255}
	case 2:
		return color.RGBA{R: 255, G: 0, B: 0, A: 255}
	default:
		return color.RGBA{R: 0, G: 255, B: 0, A: 255}
	}
}
