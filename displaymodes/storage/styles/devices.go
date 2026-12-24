package styles

import (
	"fmt"
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/iconset"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// Devices overview geometry.
const (
	// devicesPaddingPct is the panel inset, passed to both ctx.Layout and
	// ViewData.PaddingPct.
	devicesPaddingPct = 4
	// tileGapPx is the space between tiles.
	tileGapPx = 4
	// Smallest tile worth drawing, in pixels, for each arrangement of its
	// parts: icon above the label and bar, or icon beside them.
	minStackedW, minStackedH = 40, 40
	minBesideW, minBesideH   = 64, 26
	// besideAspect is how much wider than tall a tile must be to put its icon
	// beside the label and bar instead of above them.
	besideAspect = 2.2
	// tilePadPx is the inset of a tile's contents from its edge.
	tilePadPx = 2
	// activityMinH is the shortest tile that also carries a throughput graph.
	activityMinH = 72
)

// buildDevicesStyle renders every physical disk as a tile: its kind as an
// icon, its kernel name and the share of it in use, a usage bar over all its
// filesystems, and on tiles tall enough a graph of its recent throughput.
// The tiles form the grid whose tiles come out largest; disks that do not
// fit at a readable size are dropped from the end. A panel too small for any
// tile, and a host with no known disks, get the bars overview.
func buildDevicesStyle(v source.View, ctx style.StyleContext, d def) style.ViewData {
	if len(v.Disks) == 0 {
		return buildBarsStyle(v, ctx, d)
	}
	bridge := ctx.Layout(devicesPaddingPct)
	w, h := bridge.AvailableContentWidth(), bridge.AvailableContentHeight()
	g, ok := solveTiles(len(v.Disks), w, h)
	if !ok {
		return buildBarsStyle(v, ctx, d)
	}
	ox, oy := bridge.ContentOrigin()
	left, top := int(ox), int(oy) // world pixels

	icons := iconset.New(ctx, "storage device icons")
	isColor := isColorPanel(ctx)
	var vd style.ViewData
	for i := 0; i < g.n; i++ {
		r := g.tile(i, left, top)
		vd.Sprites = append(vd.Sprites, placeTile(ctx, icons, v.Disks[i], r, isColor, i)...)
	}
	modekit.GuardEmptyItems(&vd)
	return vd
}

// tileGrid is an arrangement of n equal tiles in cols columns.
type tileGrid struct {
	n, cols, rows int
	w, h          int // one tile's size
}

// tile is the rectangle of tile i, left to right then top to bottom, with a
// short last row centred.
func (g tileGrid) tile(i, left, top int) image.Rectangle {
	row, col := i/g.cols, i%g.cols
	x := left + col*(g.w+tileGapPx)
	if row == g.rows-1 {
		if inRow := g.n - row*g.cols; inRow < g.cols {
			x += (g.cols - inRow) * (g.w + tileGapPx) / 2
		}
	}
	y := top + row*(g.h+tileGapPx)
	return image.Rect(x, y, x+g.w, y+g.h)
}

// solveTiles is the arrangement of up to n tiles in a w by h area whose tiles
// come out largest, counting a tile no more than twice as wide as tall as
// wasting the excess. It drops disks from the end until tiles are readable;
// ok is false when not even one is.
func solveTiles(n, w, h int) (tileGrid, bool) {
	for count := n; count >= 1; count-- {
		best, bestScore := tileGrid{}, 0
		for cols := 1; cols <= count; cols++ {
			rows := (count + cols - 1) / cols
			tw := (w - tileGapPx*(cols-1)) / cols
			th := (h - tileGapPx*(rows-1)) / rows
			if !tileFits(tw, th) {
				continue
			}
			if score := min(tw, 2*th) * min(th, tw); score > bestScore {
				best, bestScore = tileGrid{n: count, cols: cols, rows: rows, w: tw, h: th}, score
			}
		}
		if bestScore > 0 {
			return best, true
		}
	}
	return tileGrid{}, false
}

// tileFits reports whether a tile of this size can hold its parts.
func tileFits(w, h int) bool {
	return (w >= minStackedW && h >= minStackedH) || (w >= minBesideW && h >= minBesideH)
}

// besideForm reports whether a tile of this size puts its icon beside the
// label and bar rather than above them.
func besideForm(w, h int) bool {
	return float64(w) >= besideAspect*float64(h) || h < minStackedH
}

// placeTile draws one disk in r: its icon, a label of its name and usage, its
// usage bar and, when r is tall enough, its throughput graph.
func placeTile(ctx style.StyleContext, icons *iconset.Set, disk source.DiskView, r image.Rectangle, isColor bool, idx int) []widgets.Sprite {
	r = r.Inset(tilePadPx)
	col := usageColor(disk.Pressure, isColor)
	fill := diskFill(disk)
	var out []widgets.Sprite
	add := func(sp *widgets.Sprite, label string) {
		if sp != nil {
			sp.Label = fmt.Sprintf("storage-tile-%d-%s", idx, label)
			out = append(out, *sp)
		}
	}

	// text is the area beside or below the icon.
	text := r
	if besideForm(r.Dx(), r.Dy()) {
		if sp, size := tileIcon(icons, disk.Kind, r.Dy(), r.Dy(), col); sp != nil {
			sp.Place = widgets.At(image.Pt(r.Min.X, r.Min.Y+(r.Dy()-size.Y)/2))
			add(sp, "icon")
			text.Min.X = r.Min.X + size.X + tilePadPx*2
		}
	} else {
		if sp, size := tileIcon(icons, disk.Kind, r.Dx(), r.Dy()*45/100, col); sp != nil {
			sp.Place = widgets.At(image.Pt(r.Min.X+(r.Dx()-size.X)/2, r.Min.Y))
			add(sp, "icon")
			text.Min.Y = r.Min.Y + size.Y + tilePadPx
		}
	}

	// Bottom of the text area up: the graph when there is room, then the bar,
	// then the label in what is left.
	barH := max(4, text.Dy()/6)
	bottom := text.Max.Y
	if r.Dy() >= activityMinH && text.Dy() > 3*barH {
		gh := text.Dy() / 4
		g := image.Rect(text.Min.X, bottom-gh, text.Max.X, bottom)
		both := combinedHistory(disk)
		add(rateGraph(g, both, rateScale(both, nil), isColor), "graph")
		bottom -= gh + tilePadPx
	}
	bar := image.Rect(text.Min.X, bottom-barH, text.Max.X, bottom)
	add(usageBar(bar, fill, col, isColor), "bar")
	bottom = bar.Min.Y - tilePadPx

	box := image.Rect(text.Min.X, text.Min.Y, text.Max.X, bottom)
	add(tileLabel(ctx, fmt.Sprintf("%s %s", disk.Name, pctText(fill)), box, col), "label")
	return out
}

// tileIcon is the icon for kind at the largest whole scale, up to
// heroIconScale, that fits a box of w by h, with its size; nil when none fits.
func tileIcon(icons *iconset.Set, kind host.DiskKind, w, h int, col color.RGBA) (*widgets.Sprite, image.Point) {
	if !icons.OK() {
		return nil, image.Point{}
	}
	ink := icons.Size(kindIcon(kind), 1)
	if ink.X <= 0 || ink.Y <= 0 {
		return nil, image.Point{}
	}
	scale := min(heroIconScale, w/ink.X, h/ink.Y)
	if scale < 1 {
		return nil, image.Point{}
	}
	return icons.Sprite(kindIcon(kind), scale, col, ""), icons.Size(kindIcon(kind), scale)
}

// tileLabel is text in the largest face that fits box whole, centred
// horizontally and at the top of box. Nil when no face fits.
func tileLabel(ctx style.StyleContext, text string, box image.Rectangle, col color.RGBA) *widgets.Sprite {
	face := textsprite.Fit(ctx.Catalog(), "", text, image.Pt(box.Dx(), box.Dy()))
	if face == nil {
		return nil
	}
	m := face.Metrics()
	return textlabel.Render(textlabel.Config{
		Text:       text,
		Bounds:     image.Rect(box.Min.X, box.Min.Y, box.Max.X, box.Min.Y+m.RowHeight),
		Font:       face,
		Alignment:  textlabel.Center,
		Foreground: col,
	})
}

// diskFill is the share of the disk's filesystems' capacity in use.
func diskFill(d source.DiskView) float64 {
	var used, total uint64
	for _, f := range d.Filesystems {
		used += f.UsedBytes
		total += f.TotalBytes
	}
	if total == 0 {
		return 0
	}
	return float64(used) / float64(total)
}

// combinedHistory is the disk's read and write history added together,
// sample by sample, aligned at the newest end.
func combinedHistory(d source.DiskView) []host.BytesPerSecond {
	n := max(len(d.ReadHistory), len(d.WriteHistory))
	out := make([]host.BytesPerSecond, n)
	for i := range out {
		if j := i - (n - len(d.ReadHistory)); j >= 0 {
			out[i] += d.ReadHistory[j]
		}
		if j := i - (n - len(d.WriteHistory)); j >= 0 {
			out[i] += d.WriteHistory[j]
		}
	}
	return out
}
