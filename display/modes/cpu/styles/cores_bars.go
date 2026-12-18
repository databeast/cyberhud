package styles

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
)

// Bar-only rows (no labels) use the tightest pitch that still separates bars:
// a 2px bar plus a 1px gap.
const barOnlyMinPitch = 3

// coresBarsBuild is the "cores-bars" sub-style engine, the load wall: one bar
// per CPU core, every core always shown, each bar's fill and color carrying
// the load (green→amber→red on color panels).
//
// Each row carries an "N:pct%" label only when labels genuinely fit: the
// widest possible label, measured with the real font, must take at most half
// the width, and every core must fit at a legible label row height. Otherwise
// the wall drops the labels and draws full-width bars at a tighter pitch, so
// narrow and short panels still show every core instead of clipped text.
//
// The view is rendered entirely in the pixel-anchored sprite plane: each
// core's label is a textlabel sprite and its bar a progressbar sprite, both
// positioned by the same per-row pixel arithmetic. Items stays empty so the
// renderer's row text layout is never engaged; mixing row-flowed text with
// absolute-pixel sprites is what made earlier attempts desync and clump.
func coresBarsBuild(snap source.Snapshot, ctx style.StyleContext, p Params) style.ViewData {
	sample := snap.Cores
	if sample == nil {
		return modekit.Message(ctx, "(no data)")
	}

	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 0})
	isColor := isColorPanel(ctx)
	wOx, wOy := bridge.ContentOrigin()
	ox, oy := int(wOx), int(wOy) // world pixels
	width := bridge.AvailableContentWidth()
	availH := bridge.AvailableContentHeight()
	coreCount := len(sample)

	// Label geometry from the font the labels draw with. The probe is the
	// widest label this core count can produce, so the column never resizes as
	// loads change.
	m := ctx.Metrics(tiercatalog.TierNormal)
	rowH := m.RowHeight()
	labelW := m.TextWidth(strings.Repeat("8", len(strconv.Itoa(coreCount-1))) + ":100%")
	labelPitch := rowH + 2
	showLabels := m.Usable() && labelW <= width/2 && availH/labelPitch >= coreCount

	minPitch := barOnlyMinPitch
	if showLabels {
		minPitch = labelPitch
	}

	// Distribute cores across the full available height so the wall fills the
	// panel. If even the minimum pitch cannot fit every core, cap the count.
	count := coreCount
	if availH/minPitch < count {
		count = availH / minPitch
	}
	if count < 1 {
		return modekit.Message(ctx, "(too small)")
	}
	rowPitch := availH / count

	// Centre the block (rowPitch*count may fall slightly short of availH).
	baseY := oy + (availH-count*rowPitch)/2

	barX := ox
	if showLabels {
		barX = ox + labelW + 2
	}
	barRight := ox + width

	// Bar fills most of its slice vertically, with a gap between rows that
	// shrinks with the pitch (4px at label pitch, down to 1px when tight).
	gap := 4
	if !showLabels {
		gap = max(1, min(4, rowPitch/4))
	}
	barH := max(2, min(rowPitch-gap, 28)) // cap keeps bars sane on huge panels

	face := textsprite.Face(ctx.Catalog(), "", tiercatalog.TierNormal)
	var vd style.ViewData
	for i := 0; i < count; i++ {
		slotTop := baseY + i*rowPitch
		barTop := slotTop + (rowPitch-barH)/2
		load := sample[i]
		col := loadColor(load, isColor)

		if showLabels {
			labelTop := slotTop + (rowPitch-rowH)/2
			labelSprite := textlabel.Render(textlabel.Config{
				Text:       fmt.Sprintf("%d:%d%%", i, int(load*100+0.5)),
				Bounds:     image.Rect(ox, labelTop, ox+labelW, labelTop+rowH),
				Font:       face,
				Alignment:  textlabel.Left,
				Foreground: col,
			})
			if labelSprite != nil {
				labelSprite.Label = "core-label-" + strconv.Itoa(i)
				vd.Sprites = append(vd.Sprites, *labelSprite)
			}
		}

		if barRight-barX >= 4 {
			bar := progressbar.Render(progressbar.Config{
				Style:       progressbar.Linear,
				Value:       load,
				Bounds:      image.Rect(barX, barTop, barRight, barTop+barH),
				Foreground:  col,
				Background:  trackBG,
				Gradient:    loadShading(col, ctx),
				RoundedCaps: true,
			})
			if bar != nil {
				bar.Label = "core-bar-" + strconv.Itoa(i)
				vd.Sprites = append(vd.Sprites, *bar)
			}
		}
	}
	return vd
}
