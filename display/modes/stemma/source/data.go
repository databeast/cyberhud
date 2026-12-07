package source

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// NoDevicesText is shown in place of the device list when nothing was found.
const NoDevicesText = "(no devices found)"

// The present/absent color pair of a device's row, by what the panel can show.
//
// A 1-bit panel turns any color under luminance 128 black, and the green and
// red below are both under it (about 127 and 61): drawn there, the text would
// vanish. So mono panels get white for both and show presence through the
// row's mark and status icon alone.
var (
	// ColorPalette is for panels that show color.
	ColorPalette = sharedcolor.NewBinaryPalette(
		color.RGBA{0x00, 0xCC, 0x44, 0xFF}, // present: green
		color.RGBA{0xCC, 0x00, 0x00, 0xFF}, // absent: red
	)
	// GrayscalePalette is for panels with gray levels but no color.
	GrayscalePalette = sharedcolor.NewBinaryPalette(
		color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}, // present: white
		color.RGBA{0x96, 0x96, 0x96, 0xFF}, // absent: mid gray
	)
	// MonoPalette is for 1-bit panels.
	MonoPalette = sharedcolor.NewBinaryPalette(
		color.RGBA{0xFF, 0xFF, 0xFF, 0xFF},
		color.RGBA{0xFF, 0xFF, 0xFF, 0xFF},
	)
)

var (
	// ColorPresent is the color-panel row color of a device that answered the last scan.
	ColorPresent color.Color = ColorPalette.Active
	// ColorAbsent is the color-panel row color of a known device that did not.
	ColorAbsent color.Color = ColorPalette.Inactive
)

// PaletteFor returns the row palette for a panel capability, given as
// textlayout.TextHints.Capability.
func PaletteFor(capability int) sharedcolor.BinaryPalette {
	switch {
	case capability >= textlayout.CapColorSlow:
		return ColorPalette
	case capability >= textlayout.CapGrayscaleSlow:
		return GrayscalePalette
	default:
		return MonoPalette
	}
}

// Snapshot is everything a stemma style needs to place one frame: the device
// rows with their text, color and status icon already decided, and the counts
// for the one-line summary. A style never looks at a Device or decides what a
// row says.
type Snapshot struct {
	// Rows is one entry per known device, in scan order (bus, then address).
	Rows []Row

	// Present and Total count the devices that answered, and all known ones.
	Present, Total int

	// HasIcons reports that an icon resolver was available, so the status icon
	// of each row is expected in Row.Icon.
	HasIcons bool
}

// Summary is the one-line device count, e.g. "3/5 present".
func (s Snapshot) Summary() string {
	return fmt.Sprintf("%d/%d present", s.Present, s.Total)
}

// Row is one device, resolved for display.
type Row struct {
	// Present reports whether the device answered the last scan.
	Present bool

	// Mark is the plain-text presence marker ("+" or "-"), for a row that has
	// no status icon to show it.
	Mark string

	// Candidates is the row text in descending order of detail: bus, address
	// and name; address and name; name; address and short name; short name. A
	// layout takes the first that fits its width, so a narrow panel drops the
	// bus label, then the address, then shortens the name, rather than cutting
	// it. It always holds at least one entry.
	Candidates []string

	// Color is the row color for this device's presence.
	Color color.Color

	// Icon is the status icon (check or error), or nil when it did not resolve.
	Icon image.Image

	// Label names the status icon's sprite.
	Label string
}

// NewSnapshot resolves a device list into a Snapshot. capability is the
// panel's textlayout.TextHints.Capability, which decides the row colors.
// getIcon resolves icon names to images (typically icons.Get) and may be nil.
func NewSnapshot(devs []*Device, capability int, getIcon func(name string) (image.Image, bool)) Snapshot {
	palette := PaletteFor(capability)
	snap := Snapshot{
		Rows:     make([]Row, len(devs)),
		Total:    len(devs),
		HasIcons: getIcon != nil,
	}
	for i, d := range devs {
		if d.Present {
			snap.Present++
		}
		snap.Rows[i] = newRow(d, palette, getIcon)
	}
	return snap
}

func newRow(d *Device, palette sharedcolor.BinaryPalette, getIcon func(name string) (image.Image, bool)) Row {
	short := shortName(d)
	row := Row{
		Present: d.Present,
		Mark:    presenceMark(d),
		Candidates: []string{
			fmt.Sprintf("%s 0x%02X %s", busLabel(d), d.Addr, d.Name),
			fmt.Sprintf("0x%02X %s", d.Addr, d.Name),
			d.Name,
			fmt.Sprintf("0x%02X %s", d.Addr, short),
			short,
		},
		Color: palette.Select(d.Present),
		Label: fmt.Sprintf("stemma-0x%02X-status", d.Addr),
	}
	if getIcon != nil {
		name := "error"
		if d.Present {
			name = "check"
		}
		if img, ok := getIcon(name); ok {
			row.Icon = img
		}
	}
	return row
}

func busLabel(d *Device) string {
	bus := strings.TrimSpace(d.Bus)
	if bus == "" {
		return "(no bus)"
	}
	return bus
}

// presenceMark is the row's plain-text presence marker. It is ASCII because the
// panel fonts have no check or cross glyph: they would draw as a missing-glyph
// box.
func presenceMark(d *Device) string {
	if d.Present {
		return "+"
	}
	return "-"
}

// shortName is the device name cut to its first word, which for the known
// devices is the chip ("SSD1306 OLED display" -> "SSD1306"). It is the last
// resort of a narrow panel, which would otherwise have to cut a long name.
func shortName(d *Device) string {
	if f := strings.Fields(d.Name); len(f) > 0 {
		return f[0]
	}
	return "unknown"
}
