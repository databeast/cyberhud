package ui

import (
	"strings"

	"github.com/databeast/cyberhud/display/style"
)

// logStyleSelection logs the style a region's mode resolved, when the mode or
// style differs from what was last logged for the region. A report with no
// name (a mode without style dispatch) logs nothing.
func (rr *RegionRenderer) logStyleSelection(regionName, modeID string, report style.StyleReport) {
	if report.Name == "" {
		return
	}
	// The pin list is part of the key, so a change of pins logs once. The NUL
	// separators cannot appear in a mode id, style name or pin reason.
	current := modeID + ":" + report.Name + "\x00" + strings.Join(report.Pins, "\x00")
	if prev, ok := rr.styleLog.Load(regionName); ok && prev.(string) == current {
		return
	}
	rr.styleLog.Store(regionName, current)

	rr.logf("style: region=%s mode=%s style=%s reason=%s",
		regionName, modeID, report.Name, report.Reason)

	// Pins are fonts the style uses although the catalog did not choose them.
	if len(report.Pins) > 0 {
		rr.logf("style: region=%s mode=%s pins=%q", regionName, modeID, report.Pins)
	}

	// A style below the panel's capability leaves the panel under-driven (a
	// color panel running a mono-only mode). Say so, so it is visible.
	if report.CapGap() > 0 {
		rr.logf("style: region=%s mode=%s UNDER-UTILIZES panel: panel=%s style uses %s (gap=%d tier(s))",
			regionName, modeID, report.PanelCap, report.StyleCap, report.CapGap())
	}
}
