package styles

import (
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// listPaddingPct is the padding of every stemma layout that uses the shared
// row solver (the list, the summary line and the no-devices notice). The
// bridge, the metrics and the emitted ViewData all use this one value.
const listPaddingPct = 2

// defaultCeiling is the largest font tier a stemma layout will pick when the
// style's Params do not set one. A single device on a big panel would
// otherwise be drawn in the largest font in the catalog.
const defaultCeiling = tiercatalog.TierLarge

// ceiling is the largest tier this style may use.
func (p Params) ceiling() tiercatalog.Tier {
	if p.MaxTier == "" {
		return defaultCeiling
	}
	return p.MaxTier
}

// tiersDown is the catalog's tiers from ceiling down to the smallest, one per
// distinct font so the same face is never measured twice.
func tiersDown(ctx style.StyleContext, ceiling tiercatalog.Tier) []tiercatalog.Tier {
	all := ctx.FontCatalog().Tiers()
	ceil := tiercatalog.NormalizeTier(ceiling)
	var out []tiercatalog.Tier
	seen := map[string]bool{}
	started := false
	for i := len(all) - 1; i >= 0; i-- {
		t := tiercatalog.NormalizeTier(all[i])
		if t == ceil {
			started = true
		}
		if !started {
			continue
		}
		id := ctx.Entry(t).FontID
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, t)
	}
	if len(out) == 0 {
		out = []tiercatalog.Tier{tiercatalog.TierNormal}
	}
	return out
}

// centeredLine is one line of text, centered on the panel at the largest font
// that fits it. It is the layout of the summary and of the no-devices notice.
// When even the smallest font is too wide the line is still emitted whole, in
// that smallest font, and the renderer clips it at the panel edge.
func centeredLine(ctx style.StyleContext, text string, ceiling tiercatalog.Tier) style.ViewData {
	bridge := ctx.Layout(listPaddingPct)
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		vd := style.ViewData{}
		style.GuardEmptyItems(&vd)
		return vd
	}

	tiers := tiersDown(ctx, ceiling)
	var (
		chosen tiercatalog.Tier
		m      layout.Metrics
		res    layout.RowsResult
	)
	for i, tier := range tiers {
		m = ctx.Metrics(tier)
		chosen = tier
		if !m.Usable() {
			continue
		}
		res = bridge.LayoutRows([]layout.RowInput{{TextLen: len([]rune(text)), Font: m}})
		last := i == len(tiers)-1
		if (m.Fits(text, bridge.AvailableContentWidth()) && res.VisibleCount >= 1) || last {
			break
		}
	}
	vd := style.ViewData{
		Items:        []string{text},
		Tiers:        []tiercatalog.Tier{chosen},
		LineOffsets:  res.Offsets,
		OffsetY:      res.OffsetY,
		RowHeights:   res.RowHeights,
		Spacing:      res.Spacing,
		VisibleCount: res.VisibleCount,
		PaddingPct:   listPaddingPct,
	}
	style.GuardEmptyItems(&vd)
	return vd
}

// noDevices is the layout of an empty snapshot.
func noDevices(ctx style.StyleContext, p Params) style.ViewData {
	return centeredLine(ctx, source.NoDevicesText, p.ceiling())
}
