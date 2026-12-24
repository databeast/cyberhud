package styles

import (
	"fmt"
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/fan"
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// buildFansStyle shows the host's fans, each paired with the zone it cools.
//
// Each fan is two text rows with its icon, the same size for every fan, at the
// right edge:
//   - its name, speed in RPM and drive in percent, as far as the fan reports
//     them ("FAN0 2310rpm 48%"), or "STOP" for a stopped fan
//   - the hottest zone it cools and that zone's temperature ("CPU 46.1C"),
//     when the kernel links the fan to a zone, else a blank row
//
// The icon turns at the angle the mode resolved for it (View.FanAngles). A
// fan that is stopped while its zone is at or over the warning threshold is
// drawn in the critical color with the critical marker; any other stopped fan
// has a dimmed icon (not on mono panels, where dim would vanish). A host with no fans
// shows "no fans detected".
//
// It is the layout engine of the -fans variant styles.
func buildFansStyle(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return guarded(ctx, v, buildFans)
}

// fanRowCount is the text rows each fan takes, and so the height of its icon.
const fanRowCount = 2

func buildFans(v source.View, ctx style.StyleContext) style.ViewData {
	if len(v.Fans) == 0 {
		return modekit.Message(ctx, "no fans detected")
	}

	bridge := layout.NewLayoutBridge(ctx.Hints(), layout.BridgeConfig{PaddingPct: thermalPaddingPct})
	isColor := v.FGColor != "none"
	nativeFG := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	wOx, _ := bridge.ContentOrigin()
	ox := int(wOx) // world pixels
	width := bridge.AvailableContentWidth()

	zoneNames := map[int]string{}
	for i, name := range source.ShortNames(v.Zones) {
		zoneNames[v.Zones[i].ZoneID] = name
	}
	fanNames := source.FanNames(len(v.Fans))

	type fanRows struct {
		first int  // index of the fan's first row
		sev   int  // severity of the zone it cools, 2 for a stopped fan on a hot zone
		idle  bool // stopped with nothing to cool: its icon is drawn dim
	}
	var ln lines
	var placed []fanRows
	for i, f := range v.Fans {
		z, paired := hottestPairedZone(v.Zones, f)
		sev := 0
		if paired {
			sev = severity(z.TempC, float64(v.WarnThreshold), effectiveCritical(z, float64(v.CritThreshold)))
		}
		head := fanText(fanNames[i], f)
		stopped := source.FanStopped(f)
		alert := stopped && paired && sev >= 1
		if alert {
			sev = 2
			head += blinkIndicator
		}
		placed = append(placed, fanRows{first: len(ln.text), sev: sev, idle: stopped && !alert})
		ln.add(head, resolveAccentForTemp(v.FGColor, isColor, sev, nativeFG))
		// Every fan takes two rows, so every icon is the same size: a fan with
		// no zone leaves its second row blank rather than shrinking its icon.
		if paired {
			ln.add(fmt.Sprintf("%s %s", zoneNames[z.ZoneID], formatTemp(z.TempC, v.Unit)),
				resolveAccentForLabel(v.FGColor, isColor, sev, nativeFG))
		} else {
			ln.add("", nativeFG)
		}
	}

	// Pick the font with the full width, then again keeping room at the right
	// for an icon two rows tall.
	block := fitTextBlock(ctx, bridge, ln.text, 0, tiercatalog.TierHuge, blockCentered)
	block = fitTextBlock(ctx, bridge, ln.text, 2*block.m.RowHeight(), block.tier, blockCentered)
	var vd style.ViewData
	shown := block.emit(&vd, ln)

	mono := ctx.Hints().Capability.Mono()

	// One icon size for all fans: two rows tall, or less where the longest
	// text leaves less room at the right.
	rowH := block.m.RowHeight()
	side := fanRowCount*rowH - 2
	room := width - block.m.TextWidth(block.longestText(ln.text[:shown])) - block.m.Advance()
	side = min(side, room)
	if side < 6 {
		return vd
	}
	for i, p := range placed {
		if p.first+fanRowCount > shown {
			break // the fan's rows are cut: no icon half off the block
		}
		top := block.rowTop(p.first) + (fanRowCount*rowH-side)/2
		bounds := image.Rect(ox+width-side, top, ox+width, top+side)
		var angle float64
		if i < len(v.FanAngles) {
			angle = v.FanAngles[i]
		}
		iconFG := resolveAccentForBar(v.FGColor, isColor, p.sev, nativeFG)
		// A mono panel has no dim: there the "STOP" text carries it alone.
		if p.idle && !mono {
			iconFG = dimmed(iconFG)
		}
		if sprite := fan.Render(fan.Config{
			Bounds:     bounds,
			Angle:      angle,
			Foreground: iconFG,
		}); sprite != nil {
			sprite.Label = fmt.Sprintf("thermal-fan-%d", i)
			vd.Sprites = append(vd.Sprites, *sprite)
		}
	}
	return vd
}

// idleDimPct is how much of its color a stopped fan's icon keeps.
const idleDimPct = 30

// dimmed is c at idleDimPct of its brightness.
func dimmed(c color.RGBA) color.RGBA {
	return color.RGBA{R: uint8(int(c.R) * idleDimPct / 100), G: uint8(int(c.G) * idleDimPct / 100), B: uint8(int(c.B) * idleDimPct / 100), A: c.A}
}

// fanText is a fan's heading row: its name, then each reading it has. A
// stopped fan says so in place of the speed.
func fanText(name string, f host.Fan) string {
	if source.FanStopped(f) {
		return name + " STOP"
	}
	text := name
	if f.HasRPM {
		text += fmt.Sprintf(" %drpm", int(f.RPM))
	}
	if pct, ok := source.FanPercent(f); ok {
		text += fmt.Sprintf(" %d%%", pct)
	}
	if text == name {
		text += " --"
	}
	return text
}

// hottestPairedZone is the hottest of the zones the fan cools, and whether it
// cools any of those in zones.
func hottestPairedZone(zones []source.ZoneReading, f host.Fan) (source.ZoneReading, bool) {
	var best source.ZoneReading
	found := false
	for _, id := range f.Zones {
		for _, z := range zones {
			if z.ZoneID == id && (!found || z.TempC > best.TempC) {
				best, found = z, true
			}
		}
	}
	return best, found
}
