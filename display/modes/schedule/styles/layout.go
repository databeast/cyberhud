package styles

import (
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/schedule/source"
	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// accentName is the schedule mode's house accent: amber reads as "now / live"
// without the forbidden cyan, and dims cleanly for the secondary rows.
const accentName = "amber"

// adaptiveBuild is the single schedule layout. It resolves the view model, sizes
// the title row to the panel, fits each row whole to the content width in its own
// font (stepping down a tier, dropping a secondary row, never ellipsizing),
// and hands the renderer the complete layout solution.
func adaptiveBuild(v source.View, ctx style.StyleContext, d def) style.ViewData {
	hints := ctx.Hints()
	bridge := ctx.Layout(schedulePaddingPct)
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		return modekit.Message(ctx, "(too small)")
	}

	// Title uses the largest tier that suits the panel height; the secondary and
	// upcoming rows step one tier down so the headline dominates. Each row is then
	// sized DOWN until its whole text fits the width — never truncated. A clipped
	// "Design re..." tells a glance nothing, so a row that cannot fit even at the
	// smallest tier is dropped entirely (the title excepted: it is the one row that
	// must always show, so it falls back to the smallest tier and hard-clips at the
	// panel edge rather than vanishing).
	cw := bridge.AvailableContentWidth()
	// Title, secondary and upcoming rows: three rows deep.
	titleCeil := style.TierForHeight(ctx.FontCatalog(), hints.PixelHeight, 3)
	subCeil := style.SecondaryTier(titleCeil)

	type rowSpec struct {
		text  string
		tier  tiercatalog.Tier
		entry tiercatalog.Entry
	}
	rows := make([]rowSpec, 0, 3)

	// Title: fit down from its ceiling; if nothing fits, keep the smallest tier the
	// catalog offers and let it hard-clip at the edge — the headline is
	// non-negotiable and must never vanish.
	titleTier, ok := ctx.FitTier(v.Title, cw, titleCeil)
	if !ok {
		if all := ctx.FontCatalog().Tiers(); len(all) > 0 {
			titleTier = all[0] // ascending order: smallest first
		}
	}
	rows = append(rows, rowSpec{text: v.Title, tier: titleTier, entry: ctx.Entry(titleTier)})

	// Secondary rows: fit down from subCeil; drop the row if even the smallest
	// tier cannot render it whole.
	addFitRow := func(text string) {
		if text == "" {
			return
		}
		if tier, ok := ctx.FitTier(text, cw, subCeil); ok {
			rows = append(rows, rowSpec{text: text, tier: tier, entry: ctx.Entry(tier)})
		}
	}
	addFitRow(v.Subtitle)
	addFitRow(v.Upcoming)

	specs := make([]style.RowSpec, len(rows))
	for i, r := range rows {
		specs[i] = style.RowSpec{Text: r.text, Font: ctx.Metrics(r.tier)}
	}

	if d.p.Color && ctx.Cap() >= style.ColorSlow {
		accent := sharedcolor.ResolveAccent(accentName)
		if !v.Accent {
			// Idle / error states read in a restrained white rather than the live
			// accent, so the accent means "something is on right now".
			accent = sharedcolor.ResolveAccent("white")
		}
		for i := range specs {
			specs[i].Color = accent
			if i > 0 {
				specs[i].Color = sharedcolor.Dim(accent)
			}
		}
	}

	vd := style.ViewData{Text: ctx.LayoutRows(schedulePaddingPct, specs)}
	modekit.GuardEmptyItems(&vd)
	return vd
}
