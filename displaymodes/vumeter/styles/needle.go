package styles

import (
	"image"
	"math"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

const (
	// needleSweep is the dial's sweep in degrees, left stop to right stop.
	needleSweep = 120.0
	// maxNeedleRadius caps a dial's radius so a huge panel gets a dial, not
	// a wall.
	maxNeedleRadius = 160
	// minNeedleRadius is the smallest dial worth drawing.
	minNeedleRadius = 6
	// dialWidthPerRadius is a dial's width over its radius: the chord between
	// the two stops of a 120 degree sweep.
	dialWidthPerRadius = 1.74
)

// needleBuild is the "needle" sub-style: each channel a dial with a needle
// swinging over a dark wedge, zone ticks near the top of the scale and a
// peak-hold line.
//
// The dial is the progressbar arc with its track thickness set to its whole
// radius, so its markers run from the hub to the rim and one of them is the
// needle. The arc's bounding square reaches as far below the hub as above it;
// only the half above is kept, so the dial sits low in its cell and the
// square's empty lower half costs no room.
func needleBuild(snap source.Snapshot, ctx style.StyleContext, _ Params) style.ViewData {
	if snap.Status == source.StatusUnavailable {
		return noServer(ctx)
	}
	chs := snap.Channels
	if len(chs) == 0 {
		return modekit.Message(ctx, "(no data)")
	}
	area := contentRect(ctx)
	if area.Dx() < 4 || area.Dy() < 4 {
		return modekit.Message(ctx, "(too small)")
	}

	n := len(chs)
	sideBySide := area.Dx() >= area.Dy()
	m := ctx.Metrics(tiercatalog.TierNormal)
	face := textsprite.Face(ctx.Catalog(), "", tiercatalog.TierNormal)
	labelH := m.RowHeight()

	var vd style.ViewData
	for i, cell := range splitEven(area, n, sideBySide) {
		ch := chs[i]
		showLabel := n > 1 && m.Usable() && labelH+barGap <= cell.Dy()/3
		below := 0
		if showLabel {
			below = labelH + barGap
		}
		r := min(cell.Dy()-below-1, int(float64(cell.Dx())/dialWidthPerRadius), maxNeedleRadius)
		if r < minNeedleRadius {
			continue
		}

		// Centre the dial and its label as one block in the cell.
		top := cell.Min.Y + (cell.Dy()-(r+1+below))/2
		pivot := image.Pt(cell.Min.X+cell.Dx()/2, top+r)
		bounds := image.Rect(pivot.X-r, pivot.Y-r, pivot.X+r, pivot.Y+r)

		dial := progressbar.Render(progressbar.Config{
			Style:      progressbar.Arc,
			Bounds:     bounds,
			Foreground: white,
			Background: trackBG,
			Thickness:  r,
			SweepAngle: needleSweep,
			Markers:    needleMarkers(ch, r, ctx),
		})
		if dial != nil {
			// Keep the half above the hub: rows 0..r of the 2r square.
			dial.Image = dial.Image.SubImage(image.Rect(0, 0, 2*r, r+1)).(*image.RGBA)
			dial.Label = "vu-dial-" + string(rune('0'+i))
			vd.Sprites = append(vd.Sprites, *dial)
		}

		if !showLabel {
			continue
		}
		box := image.Rect(cell.Min.X, pivot.Y+1+barGap, cell.Max.X, pivot.Y+1+barGap+labelH)
		label := textlabel.Render(textlabel.Config{
			Text:       channelName(i, n),
			Bounds:     box,
			Font:       face,
			Alignment:  textlabel.Center,
			Foreground: white,
		})
		if label != nil {
			label.Label = "vu-label-" + channelName(i, n)
			vd.Sprites = append(vd.Sprites, *label)
		}
	}
	return vd
}

// needleMarkers are a dial's marker lines, drawn in order so later ones sit on
// top: the zone ticks, the needle, then the peak-hold line. The needle is
// several adjacent lines on a big dial, so it keeps a visible weight (a
// marker is one pixel wide).
func needleMarkers(ch source.Channel, radius int, ctx style.StyleContext) []progressbar.ThresholdMarker {
	var ms []progressbar.ThresholdMarker
	if hasShades(ctx) {
		ms = append(ms,
			progressbar.ThresholdMarker{Value: 0.78, Color: vuAmber},
			progressbar.ThresholdMarker{Value: 0.90, Color: vuRed},
		)
	}

	// One pixel of rim, in meter units: the sweep's arc length in pixels is
	// radius times its angle in radians.
	px := 1 / (float64(radius) * needleSweep * math.Pi / 180)
	col := levelColor(ch.Level, ctx)
	ms = append(ms, progressbar.ThresholdMarker{Value: ch.Level, Color: col})
	if radius >= 28 {
		ms = append(ms, progressbar.ThresholdMarker{Value: ch.Level + px, Color: col})
	}
	if radius >= 70 {
		ms = append(ms, progressbar.ThresholdMarker{Value: ch.Level - px, Color: col})
	}
	if ch.Peak-ch.Level >= 0.01 {
		ms = append(ms, progressbar.ThresholdMarker{Value: ch.Peak, Color: white})
	}
	return ms
}

// splitEven divides area into n equal cells, side by side or stacked.
func splitEven(area image.Rectangle, n int, sideBySide bool) []image.Rectangle {
	cells := make([]image.Rectangle, n)
	for i := range cells {
		if sideBySide {
			cells[i] = image.Rect(area.Min.X+area.Dx()*i/n, area.Min.Y, area.Min.X+area.Dx()*(i+1)/n, area.Max.Y)
		} else {
			cells[i] = image.Rect(area.Min.X, area.Min.Y+area.Dy()*i/n, area.Max.X, area.Min.Y+area.Dy()*(i+1)/n)
		}
	}
	return cells
}
