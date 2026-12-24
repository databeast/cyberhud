package styles

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/style/iconset"
	"github.com/databeast/cyberhud/display/style/layout"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/runtime/host"
)

// Largest whole factors a device icon is magnified by: beside a row of the
// overview, and as the header of a single disk's view.
const (
	rowIconScale  = 3
	heroIconScale = 4
)

// kindIcon is the icon font glyph for the hardware a disk sits on.
func kindIcon(k host.DiskKind) rune {
	switch k {
	case host.DiskSD:
		return font.IconSdCard
	case host.DiskEMMC:
		return font.IconSdStorage
	case host.DiskNVMe:
		return font.IconMemory
	case host.DiskUSB:
		return font.IconUsb
	case host.DiskSSD:
		return font.IconStorage
	case host.DiskHDD:
		return font.IconHardDrive
	case host.DiskVirtual:
		return font.IconMemoryAlt
	default:
		return font.IconStorage
	}
}

// iconPlan is the icon column of a view: one device icon per row, drawn at a
// whole-number scale in front of the text.
type iconPlan struct {
	set   *iconset.Set
	scale int
	// col is the width the column takes from the row, icon and gap.
	col int
}

// iconGap is the space between an icon and the text beside it: half a glyph.
func iconGap(m layout.Metrics) int { return max(2, m.Advance()/2) }

// sprite is the icon for kind, in color col, with its ink centred
// vertically in band and its left edge at x. Nil when the font has no glyph.
func (p iconPlan) sprite(kind host.DiskKind, band image.Rectangle, x int, col color.RGBA, label string) *widgets.Sprite {
	sp := p.set.Sprite(kindIcon(kind), p.scale, col, label)
	if sp == nil {
		return nil
	}
	b := sp.Image.Bounds()
	sp.Place = widgets.At(image.Pt(x, band.Min.Y+(band.Dy()-b.Dy())/2))
	return sp
}

// fitIcons is the icon column for a block of height h showing these kinds: the
// largest scale, up to maxScale, at which the tallest icon still fits. ok is
// false when even scale 1 does not fit, or the icon font is unavailable.
func fitIcons(set *iconset.Set, kinds []host.DiskKind, rowH, gap, maxScale int) (iconPlan, bool) {
	if !set.OK() || len(kinds) == 0 {
		return iconPlan{}, false
	}
	w, h := 0, 0
	for _, k := range kinds {
		size := set.Size(kindIcon(k), 1)
		w, h = max(w, size.X), max(h, size.Y)
	}
	if w <= 0 || h <= 0 || rowH < h {
		return iconPlan{}, false
	}
	scale := min(maxScale, rowH/h)
	return iconPlan{set: set, scale: scale, col: w*scale + gap}, true
}
