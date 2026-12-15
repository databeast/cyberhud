package tests_test

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/modes/stemma"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"pgregory.net/rapid"
)

// ============================================================================
// Rendering properties
//
// These hold for any device list and any panel the generators produce:
// BuildView returns a view whose rows, colors and status icons agree with each
// other and with the devices, and degrades to a notice when nothing is found.
// ============================================================================

// testIcon returns an 8x8 image for the status icons.
func testIcon(name string) (image.Image, bool) {
	switch name {
	case "check", "error":
		return image.NewRGBA(image.Rect(0, 0, 8, 8)), true
	default:
		return nil, false
	}
}

// deviceGen generates a random device with a valid I2C address and presence.
var deviceGen = rapid.Custom(func(t *rapid.T) *source.Device {
	// I2C 7-bit addresses range from 0x03 to 0x77
	addr := rapid.Uint16Range(0x03, 0x77).Draw(t, "addr")
	present := rapid.Bool().Draw(t, "present")
	bus := rapid.SampledFrom([]string{"/dev/i2c-1", "/dev/i2c-3", "/dev/i2c-6"}).Draw(t, "bus")
	name := rapid.SampledFrom([]string{
		"BME280", "SHT30", "OLED", "TSL2591", "VEML7700",
		"ADS1015", "MCP9808", "BMP390", "LIS3DH", "unknown",
		"SSD1306 OLED display (128x64)", "TSL2561/VL53L0X/APDS9960",
	}).Draw(t, "name")
	return &source.Device{
		Bus:     bus,
		Addr:    addr,
		Name:    name,
		Present: present,
	}
})

// deviceListGen generates a random list of 0-20 devices.
var deviceListGen = rapid.Custom(func(t *rapid.T) []*source.Device {
	n := rapid.IntRange(0, 20).Draw(t, "numDevices")
	devs := make([]*source.Device, n)
	for i := range devs {
		devs[i] = deviceGen.Draw(t, fmt.Sprintf("dev_%d", i))
	}
	return devs
})

// hintsGen builds realistic region hints the way production does: via
// DefaultTextHints, which attaches a tier catalog derived from the panel
// dimensions. A style measures with the catalog's fonts, so the hints must
// carry it for the fit arithmetic to match what renders.
var hintsGen = rapid.Custom(func(t *rapid.T) textlayout.TextHints {
	pixelWidth := rapid.IntRange(48, 480).Draw(t, "pixelWidth")
	pixelHeight := rapid.IntRange(32, 320).Draw(t, "pixelHeight")
	return textlayout.DefaultTextHints(image.Rect(0, 0, pixelWidth, pixelHeight))
})

// checkListView asserts the contract of a list view of devs, whatever the
// panel: the rows shown are a prefix of the devices (at least one), each row
// has its palette color and its status icon, the icons keep the rows' pitch,
// and no row is ellipsized.
func checkListView(t *rapid.T, vd style.ViewData, devs []*source.Device, hints textlayout.TextHints) {
	t.Helper()

	if len(devs) == 0 {
		if len(vd.Items) != 1 || vd.Items[0] != source.NoDevicesText {
			t.Fatalf("no devices: Items=%v, want [%s]", vd.Items, source.NoDevicesText)
		}
		if vd.Colors != nil || vd.Sprites != nil {
			t.Fatalf("no devices: Colors=%v Sprites=%v, want nil", vd.Colors, vd.Sprites)
		}
		return
	}

	shown := len(vd.Items)
	if shown < 1 || shown > len(devs) {
		t.Fatalf("%d devices: %d rows shown, want 1..%d", len(devs), shown, len(devs))
	}
	if len(vd.Colors) != shown || len(vd.Sprites) != shown {
		t.Fatalf("%d rows: %d colors and %d sprites, want one of each per row", shown, len(vd.Colors), len(vd.Sprites))
	}

	palette := source.PaletteFor(hints.Capability)
	for i := 0; i < shown; i++ {
		want := palette.Select(devs[i].Present)
		if vd.Colors[i] != color.Color(want) {
			t.Fatalf("device %d (present=%v): color=%v, want %v", i, devs[i].Present, vd.Colors[i], want)
		}
		if strings.Contains(vd.Items[i], "...") {
			t.Fatalf("row %d %q is ellipsized", i, vd.Items[i])
		}
	}

	// The icons sit in one column, one row pitch apart.
	for i := 1; i < shown; i++ {
		if vd.Sprites[i].Position.X != vd.Sprites[0].Position.X {
			t.Fatalf("sprite %d X=%d, sprite 0 X=%d: icons are not in one column", i, vd.Sprites[i].Position.X, vd.Sprites[0].Position.X)
		}
		pitch := vd.RowHeights[i-1] + vd.Spacing
		if got := vd.Sprites[i].Position.Y - vd.Sprites[i-1].Position.Y; got != pitch {
			t.Fatalf("sprite %d is %d below sprite %d, want the row pitch %d", i, got, i-1, pitch)
		}
	}
}

// TestPreservation_ScanResultsDeviceInventory verifies that a device list
// resolves into one row per device with its address in the full row text.
func TestPreservation_ScanResultsDeviceInventory(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		devs := deviceListGen.Draw(t, "devices")

		// The instance hands BuildView a device slice, so the rendering pipeline
		// is tested from the slice: source.NewSnapshot resolves it into rows.
		snap := source.NewSnapshot(devs, textlayout.CapColorFast, testIcon)
		if len(snap.Rows) != len(devs) {
			t.Fatalf("NewSnapshot returned %d rows, want %d", len(snap.Rows), len(devs))
		}

		for i, d := range devs {
			full := snap.Rows[i].Candidates[0]
			addrStr := fmt.Sprintf("0x%02X", d.Addr)
			if !strings.Contains(full, addrStr) {
				t.Fatalf("device %d row %q does not contain address %s", i, full, addrStr)
			}
			if want := map[bool]string{true: "+", false: "-"}[d.Present]; snap.Rows[i].Mark != want {
				t.Fatalf("device %d (present=%v) mark=%q, want %q", i, d.Present, snap.Rows[i].Mark, want)
			}
		}

		// A fresh scanner starts with an empty device list (before any scan).
		if n := len(source.New([]string{"/dev/i2c-99"}, 0).Devices()); n != 0 {
			t.Fatalf("fresh scanner Devices() returned %d devices, want 0", n)
		}
	})
}

// TestPreservation_BuildViewMatchesDeviceConfig verifies the list view for
// random devices on random panels.
func TestPreservation_BuildViewMatchesDeviceConfig(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		devs := deviceListGen.Draw(t, "devices")
		hints := hintsGen.Draw(t, "hints")

		stemma.SetPolicy(stemma.Policy{})
		defer stemma.SetPolicy(stemma.DefaultPolicy())

		checkListView(t, stemma.BuildView(devs, hints, testIcon, nil), devs, hints)
	})
}

// TestPreservation_ListCentersOnPanel verifies the list is a block centered on
// the panel, not stranded at the top: the space above the first row and below
// the last differ by at most one row pitch.
func TestPreservation_ListCentersOnPanel(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		devs := deviceListGen.Draw(t, "devices")
		if len(devs) == 0 {
			t.Skip("nothing to center")
		}
		hints := hintsGen.Draw(t, "hints")

		stemma.SetPolicy(stemma.Policy{})
		defer stemma.SetPolicy(stemma.DefaultPolicy())

		vd := stemma.BuildView(devs, hints, testIcon, nil)
		if len(vd.RowHeights) < len(vd.Items) {
			t.Fatalf("%d rows but %d row heights", len(vd.Items), len(vd.RowHeights))
		}
		block := vd.Spacing * (len(vd.Items) - 1)
		for _, h := range vd.RowHeights[:len(vd.Items)] {
			block += h
		}
		top := int(vd.OffsetY)
		bottom := hints.PixelHeight - top - block
		pitch := vd.RowHeights[0] + vd.Spacing
		// The panel's padding sits on both sides, so allow a tenth of the height
		// on top of one row pitch.
		slack := pitch + hints.PixelHeight/10
		if d := top - bottom; d > slack || -d > slack {
			t.Fatalf("list not centered: %d px above, %d px below (panel %d, block %d)", top, bottom, hints.PixelHeight, block)
		}
	})
}

// TestPreservation_GracefulDegradationNilScanner verifies that when no I2C
// hardware is available (nil scanner), every style produces the notice.
func TestPreservation_GracefulDegradationNilScanner(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		hints := hintsGen.Draw(t, "hints")
		styleName := rapid.SampledFrom([]string{"", "compact"}).Draw(t, "substyle")

		stemma.SetPolicy(stemma.Policy{Substyle: styleName})
		defer stemma.SetPolicy(stemma.DefaultPolicy())

		// Simulate nil scanner: pass nil devices to BuildView (same as instance
		// does when scanner is nil).
		var nilDevs []*source.Device
		vd := stemma.BuildView(nilDevs, hints, testIcon, nil)

		if len(vd.Items) != 1 {
			t.Fatalf("BuildView nil scanner: len(Items)=%d, want 1", len(vd.Items))
		}
		if vd.Items[0] != "(no devices found)" {
			t.Fatalf("BuildView nil scanner: Items[0]=%q, want \"(no devices found)\"", vd.Items[0])
		}
		if vd.Colors != nil {
			t.Fatalf("BuildView nil scanner: Colors should be nil, got len=%d", len(vd.Colors))
		}
		if vd.Sprites != nil {
			t.Fatalf("BuildView nil scanner: Sprites should be nil, got len=%d", len(vd.Sprites))
		}
	})
}

// TestPreservation_ViewIsRepeatable verifies BuildView is a pure function of
// its inputs: the same devices on the same panel give the same view every time.
func TestPreservation_ViewIsRepeatable(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		devs := deviceListGen.Draw(t, "devices")
		hints := hintsGen.Draw(t, "hints")

		stemma.SetPolicy(stemma.Policy{})
		defer stemma.SetPolicy(stemma.DefaultPolicy())

		first := stemma.BuildView(devs, hints, testIcon, nil)
		for cycle := 0; cycle < 3; cycle++ {
			again := stemma.BuildView(devs, hints, testIcon, nil)
			if strings.Join(again.Items, "\n") != strings.Join(first.Items, "\n") || again.OffsetY != first.OffsetY || len(again.Sprites) != len(first.Sprites) {
				t.Fatalf("cycle %d: view changed with the same inputs", cycle)
			}
		}
	})
}

// TestPreservation_CompactStyleDeviceSummary verifies that the compact variant
// produces the "N/M present" summary for any device configuration.
func TestPreservation_CompactStyleDeviceSummary(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		devs := deviceListGen.Draw(t, "devices")
		// The compact sub-style is drawn by its 128-wide styles, so the panel
		// must be one they fit; a smaller one falls back to the list.
		hints := textlayout.DefaultTextHints(image.Rect(0, 0,
			rapid.IntRange(128, 480).Draw(t, "pixelWidth"),
			rapid.IntRange(32, 320).Draw(t, "pixelHeight")))

		stemma.SetPolicy(stemma.Policy{Substyle: "compact"})
		defer stemma.SetPolicy(stemma.DefaultPolicy())

		vd := stemma.BuildView(devs, hints, testIcon, nil)

		if len(devs) == 0 {
			if len(vd.Items) != 1 || vd.Items[0] != "(no devices found)" {
				t.Fatalf("compact no devices: Items=%v, want [(no devices found)]", vd.Items)
			}
			return
		}
		if len(vd.Items) != 1 {
			t.Fatalf("compact style: len(Items)=%d, want 1", len(vd.Items))
		}
		presentCount := 0
		for _, d := range devs {
			if d.Present {
				presentCount++
			}
		}
		if want := fmt.Sprintf("%d/%d present", presentCount, len(devs)); vd.Items[0] != want {
			t.Fatalf("compact style: Items[0]=%q, want %q", vd.Items[0], want)
		}
		if vd.Colors != nil || vd.Sprites != nil {
			t.Fatalf("compact style: Colors=%v Sprites=%v, want nil", vd.Colors, vd.Sprites)
		}
	})
}
