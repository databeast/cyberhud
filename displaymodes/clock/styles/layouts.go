package styles

// Shared layout helpers for the clock core layouts in core.go and any
// bespoke Params.BuildFn implementations.

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// selectTier picks the primary font tier for a region of the given pixel
// height that stacks the given number of rows: the largest of the region's
// tiers that fits (style.TierForHeight).
//
// It is kept as a named local function so that a future clock-specific tier
// policy has one place to live.
func selectTier(ctx style.StyleContext, height, rows int) tiercatalog.Tier {
	return style.TierForHeight(ctx.FontCatalog(), height, rows)
}

// stackedRows counts the rows a clock layout stacks: the time row plus the
// date and weekday rows when shown.
func stackedRows(showDate, showWeekday bool) int {
	n := 1
	if showDate {
		n++
	}
	if showWeekday {
		n++
	}
	return n
}

// secondaryTier returns the tier one step below the given primary tier.
// Used to render date/weekday rows at a smaller size than the time row.
//
// Delegates to style.SecondaryTier for the same reason as selectTier.
func secondaryTier(primary tiercatalog.Tier) tiercatalog.Tier {
	return style.SecondaryTier(primary)
}
