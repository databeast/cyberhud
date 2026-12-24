package styles

import (
	"image"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

const (
	// maxBarThickness caps a bar's thickness so a huge panel gets bars, not
	// slabs.
	maxBarThickness = 56
	// barGap is the space between channel bars and between a label and its bar.
	barGap = 3
)

// segmentsBuild is the segmented LED meter, the default sub-style: each
// channel a row of lit cells whose color follows the meter's zones.
func segmentsBuild(snap source.Snapshot, ctx style.StyleContext, _ Params) style.ViewData {
	return barsBuild(snap, ctx, progressbar.Segmented)
}

// barBuild is the "bar" sub-style: each channel a solid bar with the zone
// gradient across its fill.
func barBuild(snap source.Snapshot, ctx style.StyleContext, _ Params) style.ViewData {
	return barsBuild(snap, ctx, progressbar.Linear)
}

// barsBuild lays the channels out as parallel bars: stacked rows on a
// landscape or squarish panel, side-by-side columns on a tall narrow one.
// Everything is drawn in the pixel sprite plane (text rows stay empty), so
// the labels and bars share one coordinate system.
func barsBuild(snap source.Snapshot, ctx style.StyleContext, kind progressbar.Style) style.ViewData {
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

	vertical := area.Dy()*2 > area.Dx()*3
	m := ctx.Metrics(tiercatalog.TierNormal)
	n := len(chs)

	// Labels only when every channel's fits comfortably beside (or below) its bar.
	showLabels := n > 1 && m.Usable()
	labelW := m.TextWidth("L")
	labelH := m.RowHeight()
	if vertical {
		showLabels = showLabels && labelH+barGap <= area.Dy()/4
	} else {
		showLabels = showLabels && labelW+barGap <= area.Dx()/4
	}

	bars := area
	if showLabels {
		if vertical {
			bars.Max.Y -= labelH + barGap
		} else {
			bars.Min.X += labelW + barGap
		}
	}
	cells := splitChannels(bars, n, vertical)

	face := textsprite.Face(ctx.Catalog(), "", tiercatalog.TierNormal)
	var vd style.ViewData
	for i, ch := range chs {
		cell := cells[i]
		cfg := progressbar.Config{
			Style:      kind,
			Value:      ch.Level,
			Bounds:     cell,
			Foreground: levelColor(ch.Level, ctx),
			Background: trackBG,
			Markers:    peakMarkers(ch),
		}
		if vertical {
			cfg.Orientation = progressbar.OrientVertical
		}
		switch kind {
		case progressbar.Segmented:
			cfg.Gradient = fullGradient(ctx)
			cfg.SegmentGap = segmentGap(cell, vertical)
		case progressbar.Linear:
			cfg.Gradient = fillGradient(ch.Level, ctx)
			cfg.RoundedCaps = true
		}
		if bar := progressbar.Render(cfg); bar != nil {
			bar.Label = "vu-bar-" + string(rune('0'+i))
			vd.Sprites = append(vd.Sprites, *bar)
		}

		if !showLabels {
			continue
		}
		var box image.Rectangle
		if vertical {
			box = image.Rect(cell.Min.X, bars.Max.Y+barGap, cell.Max.X, bars.Max.Y+barGap+labelH)
		} else {
			top := cell.Min.Y + (cell.Dy()-labelH)/2
			box = image.Rect(area.Min.X, top, area.Min.X+labelW, top+labelH)
		}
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

// splitChannels divides area into one cell per channel, centred as a group
// and capped at maxBarThickness across. Horizontal cells are stacked rows,
// vertical cells are columns.
func splitChannels(area image.Rectangle, n int, vertical bool) []image.Rectangle {
	cells := make([]image.Rectangle, n)
	across := area.Dy()
	if vertical {
		across = area.Dx()
	}
	pitch := min(across/n, maxBarThickness+barGap)
	thick := max(2, min(pitch-barGap, maxBarThickness))
	if n == 1 {
		thick = max(2, min(across, maxBarThickness))
		pitch = thick
	}
	group := pitch*(n-1) + thick
	start := (across - group) / 2
	for i := range cells {
		off := start + i*pitch
		if vertical {
			cells[i] = image.Rect(area.Min.X+off, area.Min.Y, area.Min.X+off+thick, area.Max.Y)
		} else {
			cells[i] = image.Rect(area.Min.X, area.Min.Y+off, area.Max.X, area.Min.Y+off+thick)
		}
	}
	return cells
}

// segmentGap is the gap between LED cells: one pixel, more on a long bar so
// the cells stay distinct.
func segmentGap(cell image.Rectangle, vertical bool) int {
	length := cell.Dx()
	if vertical {
		length = cell.Dy()
	}
	return max(1, min(3, length/200+1))
}
