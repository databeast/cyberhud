package styles

// Shared layout helpers for the USB core layouts in core.go and any
// bespoke Params.BuildFn implementations.

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// selectTier picks the primary font tier for a region of the given pixel
// height that stacks the given number of rows (style.TierForHeight).
func selectTier(ctx style.StyleContext, pixelHeight, rows int) tiercatalog.Tier {
	return style.TierForHeight(ctx.FontCatalog(), pixelHeight, rows)
}

// secondaryTier returns the tier one step below the given primary tier.
// Used to render detail rows at a smaller size than the primary heading.
//
// Delegates to style.SecondaryTier for the same reason as selectTier.
func secondaryTier(primary tiercatalog.Tier) tiercatalog.Tier {
	return style.SecondaryTier(primary)
}
