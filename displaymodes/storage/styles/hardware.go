package styles

import (
	"fmt"
	"image"
	"strings"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/iconset"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/textfmt"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// Hardware focus geometry.
const (
	// hardwarePaddingPct is the panel inset, passed to both ctx.Layout and
	// ViewData.PaddingPct.
	hardwarePaddingPct = 4
	// partGapPx is the space between two filesystems' segments of the
	// partition bar.
	partGapPx = 2
	// minPartPx is the narrowest a filesystem's segment is drawn.
	minPartPx = 4
	// minBorderedPx is the shortest a partition segment can be and still
	// carry the outline that shows its extent on panels without color.
	minBorderedPx = 5
)

// hwRow is one kind of row the hardware view can show.
type hwRow int

const (
	hwTitle hwRow = iota // the disk's model, or its kernel name
	hwInfo               // "<kind> <size>"
	hwTemp               // "T <temperature>", with a thermometer beside it
	hwRead               // "R <rate>", with its history beside it
	hwWrite              // "W <rate>", with its history beside it
	hwParts              // the partition bar: one segment per filesystem
)

// hwAttempt is one content set tried, with or without the device icon, in
// one range of font sizes.
type hwAttempt struct {
	rows  []hwRow
	icon  bool
	small bool // try the fonts below barsFloorTier instead of those at or above it
}

// hardwareAttempts is the search order for a disk with a temperature sensor.
// The icon and the static facts are dropped before the readings that change.
func hardwareAttempts(hasTemp bool) []hwAttempt {
	with := func(rows ...hwRow) []hwRow {
		out := make([]hwRow, 0, len(rows))
		for _, r := range rows {
			if r != hwTemp || hasTemp {
				out = append(out, r)
			}
		}
		return out
	}
	full := with(hwTitle, hwInfo, hwTemp, hwRead, hwWrite, hwParts)
	noTitle := with(hwInfo, hwTemp, hwRead, hwWrite, hwParts)
	noParts := with(hwInfo, hwTemp, hwRead, hwWrite)
	return []hwAttempt{
		{full, true, false},
		{full, false, false},
		{noTitle, true, false},
		{noTitle, false, false},
		{noParts, false, false},
		{noParts, false, true},
	}
}

// hwPlan is a solved hardware view: which rows, at which font, with or
// without the icon, and the row solution that places them.
type hwPlan struct {
	rows   []hwRow
	icon   *iconPlan
	tier   tiercatalog.Tier
	m      layout.Metrics
	result layout.RowsResult
	// valueChars is the width of the text on rows that carry a graph.
	valueChars int
	// headerRows is how many of the leading rows are the title and info,
	// which the icon spans and the text steps in beside.
	headerRows int
}

// buildHardwareStyle renders the disk behind the focus mount: its kind as a
// large icon, its model and size, its temperature, its read and write rates
// with a minute of history, and a bar of its partitions, one segment per
// filesystem sized by capacity and filled by usage. A disk with no known
// hardware, or a panel too small for the view, gets the activity view of the
// focus mount instead.
func buildHardwareStyle(v source.View, ctx style.StyleContext, d def) style.ViewData {
	if !v.HasFocusDisk {
		return buildFocusStyle(v, ctx, d)
	}
	bridge := ctx.Layout(hardwarePaddingPct)
	icons := iconset.New(ctx, "storage device icons")
	pl, ok := solveHardware(ctx, bridge, v.FocusDisk, v.Unit, icons)
	if !ok {
		return buildFocusStyle(v, ctx, d)
	}
	return placeHardware(ctx, bridge, pl, v.FocusDisk, v.Unit)
}

// solveHardware walks hardwareAttempts and returns the first that fits.
func solveHardware(ctx style.StyleContext, bridge layout.LayoutCalculator, disk source.DiskView, unit textfmt.ByteUnit, icons *iconset.Set) (hwPlan, bool) {
	tiers := modekit.TiersDown(ctx, barsMaxTier)
	floor := len(tiers)
	for i, t := range tiers {
		if tierBelow(ctx, t, barsFloorTier) {
			floor = i
			break
		}
	}
	for _, a := range hardwareAttempts(disk.HasTemp) {
		pass := tiers[:floor]
		if a.small {
			pass = tiers[floor:]
		}
		var set *iconset.Set
		if a.icon {
			set = icons
		}
		if pl, ok := fitHardware(ctx, bridge, disk, unit, a.rows, set, pass); ok {
			return pl, true
		}
	}
	return hwPlan{}, false
}

// fitHardware returns the first tier, largest first, at which these rows fit:
// the widest row fits the width, the icon (when icons is not nil) fits beside
// the header rows, and every row fits the height.
func fitHardware(ctx style.StyleContext, bridge layout.LayoutCalculator, disk source.DiskView, unit textfmt.ByteUnit, rows []hwRow, icons *iconset.Set, tiers []tiercatalog.Tier) (hwPlan, bool) {
	pl := hwPlan{rows: rows, valueChars: 2 + rateChars(unit)}
	headerChars := 0
	for _, r := range rows {
		switch r {
		case hwTitle, hwInfo:
			pl.headerRows++
			headerChars = max(headerChars, len(hwText(r, disk, unit)))
		}
	}
	bodyChars := pl.valueChars + barGutterChars + minGraphChars
	avail := bridge.AvailableContentWidth()
	for _, tier := range tiers {
		m := ctx.Metrics(tier)
		if !m.Usable() || !m.Fits(strings.Repeat("M", bodyChars), avail) {
			continue
		}
		pl.icon = nil
		iconCol := 0
		if icons != nil {
			if pl.headerRows == 0 {
				continue
			}
			ip, ok := fitIcons(icons, []host.DiskKind{disk.Kind}, pl.headerRows*m.RowHeight(), iconGap(m), heroIconScale)
			if !ok {
				continue
			}
			pl.icon, iconCol = &ip, ip.col
		}
		if headerChars > 0 && iconCol+m.TextWidth(strings.Repeat("M", headerChars)) > avail {
			continue
		}
		inputs := make([]layout.RowInput, len(rows))
		for i := range inputs {
			inputs[i] = layout.RowInput{TextLen: max(bodyChars, headerChars), Font: m}
		}
		res := bridge.LayoutRows(inputs)
		if res.VisibleCount < len(rows) {
			continue
		}
		pl.tier, pl.m, pl.result = tier, m, res
		return pl, true
	}
	return hwPlan{}, false
}

// hwText is the text of a title or info row.
func hwText(r hwRow, disk source.DiskView, unit textfmt.ByteUnit) string {
	if r == hwTitle {
		if disk.Model != "" {
			return disk.Model
		}
		return disk.Name
	}
	if disk.SizeBytes == 0 {
		return disk.Kind.String()
	}
	return disk.Kind.String() + " " + textfmt.Bytes(disk.SizeBytes, unit)
}

// placeHardware lays a solved plan out: the icon beside the header rows, the
// header text stepped in past it, the readings below with their graphs in a
// shared column, and the partition bar across the full width.
func placeHardware(ctx style.StyleContext, bridge layout.LayoutCalculator, pl hwPlan, disk source.DiskView, unit textfmt.ByteUnit) style.ViewData {
	isColor := isColorPanel(ctx)
	bands := rowBandsFor(bridge, pl.result, len(pl.rows), pl.m.RowHeight())
	wOx, _ := bridge.ContentOrigin()
	ox := int(wOx) // world pixels
	iconCol := 0
	if pl.icon != nil {
		iconCol = pl.icon.col
	}
	graphX0 := ox + pl.m.TextWidth(strings.Repeat("M", pl.valueChars)) + barGutterChars*pl.m.Advance()
	graphX1 := ox + bridge.AvailableContentWidth()
	graphH := ctx.Entry(pl.tier).GlyphHeight
	if graphH <= 0 || graphH > pl.m.RowHeight() {
		graphH = pl.m.RowHeight()
	}
	graphRect := func(i int) image.Rectangle {
		y := bands[i].Min.Y + (bands[i].Dy()-graphH)/2
		return image.Rect(graphX0, y, graphX1, y+graphH)
	}
	scale := rateScale(disk.ReadHistory, disk.WriteHistory)
	diskCol := usageColor(disk.Pressure, isColor)

	vd := style.ViewData{Text: solvedBlock(pl.result, hardwarePaddingPct)}
	vd.Text.Rows = make([]style.Row, len(pl.rows))
	add := func(sp *widgets.Sprite, label string) {
		if sp != nil {
			sp.Label = label
			vd.Sprites = append(vd.Sprites, *sp)
		}
	}
	for i, row := range pl.rows {
		r := &vd.Text.Rows[i]
		r.Font, r.Height, r.Color = pl.m, rowHeightAt(pl.result, i, pl.m), usagePlain
		switch row {
		case hwTitle, hwInfo:
			r.Text, r.X = hwText(row, disk, unit), layout.TTYX(iconCol)
		case hwTemp:
			tc := tempColor(disk.Temp, isColor)
			r.Text = fmt.Sprintf("T %*s", pl.valueChars-2, fmt.Sprintf("%dC", int(disk.Temp+0.5)))
			r.Color = tc
			add(usageBar(graphRect(i), tempFill(disk.Temp), tc, isColor), "storage-hw-temp")
		case hwRead:
			r.Text = fmt.Sprintf("R %*s", pl.valueChars-2, rateText(disk.Read, disk.RatesKnown, unit))
			add(rateGraph(graphRect(i), disk.ReadHistory, scale, isColor), "storage-hw-read")
		case hwWrite:
			r.Text = fmt.Sprintf("W %*s", pl.valueChars-2, rateText(disk.Write, disk.RatesKnown, unit))
			add(rateGraph(graphRect(i), disk.WriteHistory, scale, isColor), "storage-hw-write")
		case hwParts:
			area := image.Rect(ox, bands[i].Min.Y+(bands[i].Dy()-graphH)/2, graphX1, bands[i].Min.Y+(bands[i].Dy()-graphH)/2+graphH)
			for j, sp := range partsBar(area, disk, isColor) {
				add(&sp, fmt.Sprintf("storage-hw-part-%d", j))
			}
		}
	}
	if pl.icon != nil {
		span := image.Rect(ox, bands[0].Min.Y, ox, bands[pl.headerRows-1].Max.Y)
		add(pl.icon.sprite(disk.Kind, span, ox, diskCol, "storage-hw-icon"), "storage-hw-icon")
	}
	return vd
}

// partsBar is the disk's partition bar in bounds: one segment per filesystem,
// as wide as its share of the disk and filled to its usage, left to right in
// snapshot order. Panels that cannot show color outline each segment so the
// unused part of it still shows.
func partsBar(bounds image.Rectangle, disk source.DiskView, isColor bool) []widgets.Sprite {
	fs := disk.Filesystems
	if len(fs) == 0 || bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return nil
	}
	var sum uint64
	for _, f := range fs {
		sum += f.TotalBytes
	}
	total := max(disk.SizeBytes, sum)
	if total == 0 {
		return nil
	}
	room := bounds.Dx() - partGapPx*(len(fs)-1)
	var out []widgets.Sprite
	x := bounds.Min.X
	for _, f := range fs {
		w := max(minPartPx, int(float64(room)*float64(f.TotalBytes)/float64(total)+0.5))
		x1 := min(x+w, bounds.Max.X)
		if x1 <= x {
			break
		}
		cfg := progressbar.Config{
			Style:      progressbar.Linear,
			Value:      f.Percent(),
			Bounds:     image.Rect(x, bounds.Min.Y, x1, bounds.Max.Y),
			Foreground: usageColor(f.Pressure, isColor),
			Background: barBackground(isColor),
		}
		if !isColor && bounds.Dy() >= minBorderedPx {
			cfg.BorderWidth, cfg.BorderColor = 1, usagePlain
		}
		if sp := progressbar.Render(cfg); sp != nil {
			out = append(out, *sp)
		}
		x = x1 + partGapPx
	}
	return out
}
