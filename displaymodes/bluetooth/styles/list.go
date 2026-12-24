package styles

import (
	"image"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/fontpin"
	"github.com/databeast/cyberhud/display/style/layout"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/led"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// listCeiling is the largest face the device list uses: the region's default
// face, so the list shows as many devices as a normal row budget allows.
const listCeiling = tiercatalog.TierNormal

// The list's proportions.
const (
	// iconMinRows is how many rows the icon form must show to be chosen:
	// below it, the kind icons cost more rows than they are worth.
	iconMinRows = 3
	// maxLampDiameter keeps the lamp a lamp on panels with big fonts.
	maxLampDiameter = 12
	// lampOnlyHeight and lampOnlyWidth are the panel sizes below which no
	// text is legible: such a panel shows the selected device's lamp alone.
	lampOnlyHeight = 12
	lampOnlyWidth  = 32
)

// plan is the solved list: the face, the row pitch, and where each part of
// a row sits, as offsets from the content's left edge.
type plan struct {
	m       layout.Metrics
	pitch   int
	visible int
	gap     int

	lampD int // the lamp's diameter

	icon  font.Face // nil in the compact form
	iconW int

	textX int // where the label starts

	barW, barH int // the battery bar; zero width when no row has one
}

// listBuild is the bluetooth mode's base look, which every panel runs: one
// row per device with its state lamp, its kind icon and its name, and its
// battery bar at the right edge. The rows are windowed by the renderer from
// the snapshot's first visible row, with the selected row on the highlight
// bar, and the shown block is centred vertically.
//
// It picks the richest form the panel holds. The icon form needs rows tall
// enough for the 24px icons and at least iconMinRows of them; the compact
// form drops the icons and pitches rows at the font's own height; a panel
// too small for text shows the selected device's lamp alone. Within a form,
// the face is the largest, up to listCeiling, in which every label fits the
// width the lamp, icon and bar leave it, so every row is drawn in one face.
func listBuild(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	bridge := ctx.Layout(0)
	w, h := bridge.AvailableContentWidth(), bridge.AvailableContentHeight()
	if w <= 0 || h <= 0 {
		vd := style.ViewData{}
		modekit.GuardEmptyItems(&vd)
		return vd
	}
	if h < lampOnlyHeight || w < lampOnlyWidth {
		return lampOnlyBuild(snap, bridge)
	}
	pl, ok := solveIconForm(snap, ctx, w, h)
	if !ok {
		pl = solveCompactForm(snap, ctx, w, h)
	}
	return placeRows(snap, bridge, pl)
}

// solveIconForm is the icon form at the largest face where every label fits,
// or ok false when the panel cannot hold it.
func solveIconForm(snap source.Snapshot, ctx style.StyleContext, w, h int) (plan, bool) {
	if !hasWidgets(snap) {
		return plan{}, false
	}
	// The icons' size decides whether this form fits, so they are measured
	// first and pinned only once the form is chosen.
	im := fontpin.Measure(font.MaterialIcons24ID)
	for _, t := range modekit.TiersDown(ctx, listCeiling) {
		m := ctx.Metrics(t)
		if !m.Usable() {
			continue
		}
		pl := layoutAt(snap, m, w, max(m.RowHeight(), im.GlyphHeight+2), im.GlyphWidth)
		pl.visible = h / pl.pitch
		if pl.visible < min(iconMinRows, len(snap.Rows)) {
			return plan{}, false
		}
		if labelsFit(snap, pl, w) {
			// The icons are drawn in a face the region's tiers did not
			// choose; the style report records it.
			pl.icon = fontpin.Pin(ctx, font.MaterialIcons24ID, "device kind icons").Face
			return pl, true
		}
	}
	return plan{}, false
}

// solveCompactForm is the compact form at the largest face where every label
// fits, or at the smallest face, which clips the longest labels at the edge.
func solveCompactForm(snap source.Snapshot, ctx style.StyleContext, w, h int) plan {
	pl := layoutAt(snap, ctx.DefaultMetrics(), w, ctx.DefaultMetrics().RowHeight(), 0)
	for _, t := range modekit.TiersDown(ctx, listCeiling) {
		m := ctx.Metrics(t)
		if !m.Usable() {
			continue
		}
		pl = layoutAt(snap, m, w, m.RowHeight(), 0)
		if labelsFit(snap, pl, w) {
			break
		}
	}
	pl.pitch = max(pl.pitch, 1)
	pl.visible = max(1, h/pl.pitch)
	return pl
}

// layoutAt places a row's parts for face m at the given pitch, with room for
// icons of width iconW, or none when iconW is zero. The icon face itself is
// set by the caller once it pins it.
func layoutAt(snap source.Snapshot, m layout.Metrics, w, pitch int, iconW int) plan {
	pl := plan{m: m, pitch: pitch, gap: max(2, m.Advance()/2)}
	if !hasWidgets(snap) {
		return pl
	}
	pl.lampD = min(led.DiameterForRow(m.RowHeight()), maxLampDiameter)
	pl.textX = pl.gap + pl.lampD + pl.gap
	if iconW > 0 {
		pl.iconW = iconW
		pl.textX += iconW + pl.gap
	}
	if snap.HasBattery() {
		pl.barW = min(max(3*m.Advance(), 10), 32, w/4)
		pl.barH = min(max(m.RowHeight()/2, 3), 10)
	}
	return pl
}

// labelsFit reports whether every label fits the width its row leaves it.
func labelsFit(snap source.Snapshot, pl plan, w int) bool {
	room := w - pl.textX
	if pl.barW > 0 {
		room -= pl.barW + pl.gap
	}
	for _, r := range snap.Rows {
		if !pl.m.Fits(r.Text, room) {
			return false
		}
	}
	return true
}

// hasWidgets reports whether any row has a lamp and icon.
func hasWidgets(snap source.Snapshot) bool {
	for _, r := range snap.Rows {
		if r.Widgets {
			return true
		}
	}
	return false
}

// placeRows emits the plan: every row in its face at its pitch, the labels
// starting after the lamp and icon, and for each row in the shown window its
// lamp, icon and battery bar, centred on the row's band.
func placeRows(snap source.Snapshot, bridge layout.LayoutCalculator, pl plan) style.ViewData {
	rows := make([]style.Row, len(snap.Rows))
	for i, r := range snap.Rows {
		rows[i] = style.Row{Text: r.Text, Font: pl.m, Color: r.Color, Height: pl.pitch, X: layout.TTYX(pl.textX)}
	}
	// The eye lands on the middle of the panel, so the shown rows sit there:
	// a list shorter than the panel is centred, and one that fills it keeps
	// only the leftover pixels split above and below.
	shown := min(pl.visible, len(rows))
	offsetY := bridge.CenterY(shown * pl.pitch)
	vd := style.ViewData{Text: style.TextBlock{Rows: rows, OffsetY: offsetY, Visible: pl.visible}}
	modekit.GuardEmptyItems(&vd)

	ox, oy := bridge.ContentOrigin()
	left, top := int(ox), int(oy)+int(offsetY)
	right := left + bridge.AvailableContentWidth()
	comp := widgets.NewCompositor(widgets.SuppressionContext{
		AvailableWidth:  bridge.AvailableContentWidth(),
		AvailableHeight: bridge.AvailableContentHeight(),
	})
	start := max(0, snap.TopRow)
	for k := 0; k < shown && start+k < len(snap.Rows); k++ {
		r := snap.Rows[start+k]
		if !r.Widgets {
			continue
		}
		band := image.Rect(left, top+k*pl.pitch, right, top+(k+1)*pl.pitch)
		mid := band.Min.Y + band.Dy()/2
		x := left + pl.gap
		comp.Add(led.New(lampConfig(r.Lamp, pl.lampD, image.Pt(x, mid-pl.lampD/2))))
		x += pl.lampD + pl.gap
		if pl.icon != nil && r.Icon != 0 {
			comp.Add(textlabel.New(textlabel.Config{
				Text:       string(r.Icon),
				Bounds:     image.Rect(x, band.Min.Y, x+pl.iconW, band.Max.Y),
				Font:       pl.icon,
				Alignment:  textlabel.Center,
				Foreground: r.IconColor,
			}))
		}
		if r.Battery.Show && pl.barW > 0 {
			bar := image.Rect(right-pl.barW, mid-pl.barH/2, right, mid-pl.barH/2+pl.barH)
			comp.Add(progressbar.New(batteryConfig(r.Battery, bar)))
		}
	}
	vd.Sprites = comp.Sprites()
	return vd
}

// lampOnlyBuild is the form for panels too small for text: the selected
// device's lamp, as large as the panel allows, centred.
func lampOnlyBuild(snap source.Snapshot, bridge layout.LayoutCalculator) style.ViewData {
	vd := style.ViewData{Text: style.TextBlock{Visible: 1}}
	if snap.Cursor < 0 || snap.Cursor >= len(snap.Rows) || !snap.Rows[snap.Cursor].Widgets {
		return vd
	}
	w, h := bridge.AvailableContentWidth(), bridge.AvailableContentHeight()
	d := min(w, h, 64)
	if d < led.MinDiameter {
		return vd
	}
	ox, oy := bridge.ContentOrigin()
	at := image.Pt(int(ox)+(w-d)/2, int(oy)+(h-d)/2)
	comp := widgets.NewCompositor(widgets.SuppressionContext{AvailableWidth: w, AvailableHeight: h})
	comp.Add(led.New(lampConfig(snap.Rows[snap.Cursor].Lamp, d, at)))
	vd.Sprites = comp.Sprites()
	return vd
}

// lampConfig is a state lamp of diameter d with its body's top-left at at:
// filled when lit, an outline round its paper interior when not.
func lampConfig(l source.Lamp, d int, at image.Point) led.Config {
	cfg := led.Config{
		Shape:      led.Circle,
		State:      led.On,
		Brightness: -1.0,
		Diameter:   d,
		Bounds:     image.Rectangle{Min: at},
		Foreground: l.Color,
		Background: l.Paper,
	}
	if !l.Lit {
		cfg.State = led.Off
		cfg.BorderWidth, cfg.BorderColor = 1, l.Color
	}
	return cfg
}

// batteryConfig is a battery bar filling bounds.
func batteryConfig(b source.Battery, bounds image.Rectangle) progressbar.Config {
	return progressbar.Config{
		Style:       progressbar.Linear,
		Value:       b.Level,
		Bounds:      bounds,
		Foreground:  b.Color,
		Background:  b.Track,
		BorderWidth: 1,
		BorderColor: b.Border,
	}
}
