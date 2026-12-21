package styles

import (
	"image"

	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
)

// gaugePaddingPct is the content padding of the combined-gauge layout.
const gaugePaddingPct = 4

// gaugeLabel is the caption drawn in the gauge's hub.
const gaugeLabel = "CPU"

// gaugeLabelTiers are the label font tiers to try, largest first.
var gaugeLabelTiers = []tiercatalog.Tier{
	tiercatalog.TierColossal, tiercatalog.TierHuge, tiercatalog.TierLarge,
	tiercatalog.TierNormal, tiercatalog.TierSmall,
}

// combinedGaugeBuild is the "combined-gauge" sub-style engine: one 270° arc
// gauge for overall CPU load (the mean across cores), sized to the smaller
// panel dimension and centred, filled and colored by that load, with "CPU" in
// its hub.
//
// Like cores-bars, the view lives entirely in the pixel sprite plane; Text.Rows
// stays empty.
func combinedGaugeBuild(snap source.Snapshot, ctx style.StyleContext, p Params) style.ViewData {
	if len(snap.Cores) == 0 {
		return modekit.Message(ctx, "(no data)")
	}

	bridge := ctx.Layout(gaugePaddingPct)
	wOx, wOy := bridge.ContentOrigin()
	ox, oy := int(wOx), int(wOy) // world pixels
	cw := bridge.AvailableContentWidth()
	ch := bridge.AvailableContentHeight()
	size := min(cw, ch)
	if size < 12 {
		return modekit.Message(ctx, "(too small)")
	}

	load := meanLoad(snap.Cores)
	col := loadColor(load, isColorPanel(ctx))

	gx := ox + (cw-size)/2
	gy := oy + (ch-size)/2
	thickness := max(2, min(size/10, 60))

	var vd style.ViewData
	if gauge := progressbar.Render(progressbar.Config{
		Style:       progressbar.Arc,
		Orientation: progressbar.OrientHorizontal,
		Value:       load,
		Bounds:      image.Rect(gx, gy, gx+size, gy+size),
		Foreground:  col,
		Background:  trackBG,
		Gradient:    loadShading(col, ctx),
		Thickness:   thickness,
		SweepAngle:  270,
		RoundedCaps: true,
	}); gauge != nil {
		gauge.Label = "cpu-gauge"
		vd.Sprites = append(vd.Sprites, *gauge)
	}

	// Label band: centred in the hub, a third of the hub tall and 60% wide.
	hub := size - 2*thickness
	bandW := hub * 6 / 10
	bandH := hub / 3
	if tier, ok := fitLabelTier(ctx, gaugeLabel, bandW, bandH); ok {
		rowH := ctx.Metrics(tier).RowHeight()
		cx := gx + size/2
		cy := gy + size/2
		top := cy - rowH/2
		if lbl := textlabel.Render(textlabel.Config{
			Text:       gaugeLabel,
			Bounds:     image.Rect(cx-bandW/2, top, cx+bandW/2, top+rowH),
			Font:       textsprite.Face(ctx.Catalog(), "", tier),
			Alignment:  textlabel.Center,
			Foreground: col,
		}); lbl != nil {
			lbl.Label = "cpu-gauge-label"
			vd.Sprites = append(vd.Sprites, *lbl)
		}
	}
	return vd
}

// fitLabelTier returns the largest tier whose font fits text within w×h.
func fitLabelTier(ctx style.StyleContext, text string, w, h int) (tiercatalog.Tier, bool) {
	for _, tier := range gaugeLabelTiers {
		m := ctx.Metrics(tier)
		if m.Usable() && m.RowHeight() <= h && m.Fits(text, w) {
			return tier, true
		}
	}
	return "", false
}

// meanLoad returns the average of per-core loads.
func meanLoad(cores []float64) float64 {
	var sum float64
	for _, c := range cores {
		sum += c
	}
	return sum / float64(len(cores))
}
