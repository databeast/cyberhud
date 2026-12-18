package style

import "github.com/databeast/cyberhud/display/surface/tiercatalog"

// Default tier selection heuristics.
//
// # Why these live here
//
// "Pick a font tier based on how tall the region is" is a decision every tiered
// display mode has to make, and it is not mode-specific. The clock mode grew its
// own copy as selectTier in display/modes/clock/styles/layouts.go, with a ladder of
// height thresholds. Any second mode wanting the same behaviour would have
// reinvented it, and the two copies would drift — which is exactly how the display
// system accumulated its other duplicated-layout-math bugs.
//
// These helpers are defaults, not policy. A style that wants a specific tier still
// sets Params.Tier (or its mode's equivalent) and overrides the heuristic entirely.
// The framework never forces a tier on a style; it only answers the question when
// the style declines to.

// TierForHeight returns the largest tier of the region's catalog whose rows
// fit minRows deep in pixelHeight (Req 14.5): entry.RowHeight*minRows <=
// pixelHeight. A minRows below 1 counts as 1, the style that declares no
// MinRows. It is measured against the fonts the region actually has, so there
// are no pixel cutoffs to keep in step with the catalog.
//
// When no tier fits, or the catalog is empty, it returns the smallest tier
// the catalog offers (TierSmall for an empty one), the safest request.
func TierForHeight(cat tiercatalog.Catalog, pixelHeight, minRows int) tiercatalog.Tier {
	if minRows < 1 {
		minRows = 1
	}
	tiers := cat.Tiers() // ascending: smallest first
	if len(tiers) == 0 {
		return tiercatalog.TierSmall
	}
	for i := len(tiers) - 1; i >= 0; i-- {
		if e := cat.Entry(tiers[i]); e.RowHeight > 0 && e.RowHeight*minRows <= pixelHeight {
			return tiers[i]
		}
	}
	return tiers[0]
}

// SecondaryTier returns the tier one step below primary, for rows that should read
// as subordinate to the main row (a date under a time, a label under a value).
//
// TierFull and TierColossal both step down to TierHuge: TierFull is "the largest
// font that fits" rather than a size, so its neighbour below is the largest named
// tier. Unrecognized tiers step down to TierSmall, which cannot overflow.
func SecondaryTier(primary tiercatalog.Tier) tiercatalog.Tier {
	switch primary {
	case tiercatalog.TierFull, tiercatalog.TierColossal:
		return tiercatalog.TierHuge
	case tiercatalog.TierHuge:
		return tiercatalog.TierLarge
	case tiercatalog.TierLarge:
		return tiercatalog.TierNormal
	case tiercatalog.TierNormal:
		return tiercatalog.TierSmall
	default:
		return tiercatalog.TierSmall
	}
}
