package source

import (
	"image/color"

	"github.com/databeast/cyberhud/runtime/host"
)

// Row is one line of the list as a style draws it, every part already
// decided: the label and its color, and for a device or the power row the
// state lamp, the kind icon and the battery bar beside it.
type Row struct {
	Text  string
	Color color.Color

	// Widgets is whether the row has a lamp and icon: a device or the power
	// row. A message row is text alone.
	Widgets bool
	// Icon is the row's Material Icons glyph, drawn in IconColor.
	Icon      rune
	IconColor color.RGBA
	Lamp      Lamp
	Battery   Battery
}

// Lamp is a row's state lamp: lit in Color, or unlit as an outline in Color
// around a Paper interior.
type Lamp struct {
	Lit   bool
	Color color.RGBA
	Paper color.RGBA
}

// Battery is a row's charge bar, shown only when the device reports a charge:
// Level of the bar filled in Color over Track, outlined in Border.
type Battery struct {
	Show   bool
	Level  float64
	Color  color.RGBA
	Track  color.RGBA
	Border color.RGBA
}

// Snapshot is everything a bluetooth style needs to place one frame: the
// rows, the highlighted row and the first visible row. A style never looks at
// a device or decides what a row says or what color it is.
type Snapshot struct {
	Rows   []Row
	Cursor int
	TopRow int
}

// HasBattery reports whether any row shows a battery bar, so a style can
// leave the bar's room out when none does.
func (s Snapshot) HasBattery() bool {
	for _, r := range s.Rows {
		if r.Battery.Show {
			return true
		}
	}
	return false
}

// BuildData returns the snapshot of entries for a panel of the given
// palette, with the selection at cursor and the list scrolled to topRow.
// blinkOn is the busy lamp's phase this frame: a lamp whose action is
// running is lit only while it is true.
func BuildData(entries []Entry, pal Palette, cursor, topRow int, blinkOn bool) Snapshot {
	rows := make([]Row, len(entries))
	for i, e := range entries {
		rows[i] = buildRow(e, pal.onRow(i == cursor), blinkOn)
	}
	return Snapshot{Rows: rows, Cursor: cursor, TopRow: topRow}
}

// buildRow is e's row in pal.
func buildRow(e Entry, pal Palette, blinkOn bool) Row {
	r := Row{Text: e.Label, Color: pal.TextFor(e)}
	if e.Kind == KindInfo {
		return r
	}
	r.Widgets = true
	r.Icon = IconFor(e)
	r.IconColor = pal.TextFor(e)
	r.Lamp = Lamp{Color: pal.LampFor(e), Paper: pal.Paper}
	switch e.State {
	case StateConnected, StateFailed:
		r.Lamp.Lit = true
	case StateBusy:
		r.Lamp.Lit = blinkOn
	}
	if e.HasBattery {
		r.Battery = Battery{
			Show:   true,
			Level:  float64(e.Battery) / 100,
			Color:  pal.BatteryFor(e.Battery),
			Track:  pal.Track,
			Border: pal.TextFor(e),
		}
	}
	return r
}

// The charge levels at which a battery bar turns amber, then red.
const (
	LowBattery      host.BatteryPercent = 20
	CriticalBattery host.BatteryPercent = 10
)
