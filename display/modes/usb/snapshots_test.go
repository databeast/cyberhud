package usb_test

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/usb"
	"github.com/databeast/cyberhud/display/modes/usb/source"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestUSBSubstylePins guards the snapshot tests: pinning a style's sub-style
// on its own panel must select that style.
func TestUSBSubstylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "usb", usb.UsbRegistry)
}

// testUSBSnapshot returns a deterministic USB Snapshot for snapshot rendering.
func testUSBSnapshot() usb.Snapshot {
	return usb.Snapshot{
		Sequence:        7,
		Connected:       true,
		HasLast:         true,
		LastConnectedAt: time.Date(2024, 1, 15, 14, 30, 0, 0, time.UTC),
		Device: source.DeviceInfo{
			Key:          "usb1-1.2",
			VendorID:     "2341",
			ProductID:    "0043",
			Manufacturer: "Arduino",
			Product:      "Mega 2560",
			Serial:       "557353132383519011C2",
			BusNum:       "001",
			DevNum:       "004",
			DeviceClass:  "CDC",
		},
	}
}

// Devices plugged in during the GIF's story.
var (
	storyKeyboard = source.DeviceInfo{
		Key: "usb1-1.1", VendorID: "046d", ProductID: "c31c",
		Manufacturer: "Logitech", Product: "K120 Keyboard",
		BusNum: "001", DevNum: "005", DeviceClass: "HID",
	}
	storyDrive = source.DeviceInfo{
		Key: "usb1-1.3", VendorID: "0781", ProductID: "5583",
		Manufacturer: "SanDisk", Product: "Ultra Fit",
		Serial: "4C530001230811114583", BusNum: "001", DevNum: "006", DeviceClass: "Mass Storage",
	}
)

// usbStoryReadings is the length of the USB story, in readings.
const usbStoryReadings = 12

// storyUSB is reading i of the story: the port is empty, a keyboard is
// plugged in, unplugged (the mode holds it as the last device seen), then a
// flash drive goes in.
func storyUSB(i int) usb.Snapshot {
	at := time.Date(2024, 1, 15, 14, 30, 0, 0, time.UTC)
	switch {
	case i < 2:
		return usb.Snapshot{Sequence: 1}
	case i < 5:
		return usb.Snapshot{Sequence: 2, Connected: true, HasLast: true, LastConnectedAt: at, Device: storyKeyboard}
	case i < 8:
		return usb.Snapshot{Sequence: 3, HasLast: true, LastConnectedAt: at, Device: storyKeyboard}
	default:
		return usb.Snapshot{Sequence: 4, Connected: true, HasLast: true, LastConnectedAt: at.Add(6 * time.Second), Device: storyDrive}
	}
}

// framesPerReading paces the story GIF: two readings a second at 33 ms frames.
const framesPerReading = 15

// snapshotMode is usb's snapshots: every style at its own panel size over a
// connected device, so the full, compact and minimal layouts and every
// aspect ratio are exercised, and the story on the square median panel as a
// GIF, one scripted reading every framesPerReading frames.
func snapshotMode() snapshot.Mode {
	story := usb.DefaultPolicy()
	story.Substyle = ""
	return snapshot.Mode{
		ID:     "usb",
		Styles: snapshot.FromStyles(usb.UsbRegistryEnumerate()),
		Prepare: func(s snapshot.StyleInfo) func() {
			p := usb.DefaultPolicy()
			p.Substyle = s.Substyle
			return func() { usb.SetTestMonitorState(testUSBSnapshot(), p) }
		},
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(framesPerReading * usbStoryReadings),
			snapshot.WithPreRender(func() { usb.SetTestMonitorState(storyUSB(0), story) }),
			snapshot.WithBeforeFrame(func(frame int) {
				// Re-seeding every frame also keeps the mode from rescanning
				// the host's own USB tree mid-story.
				usb.SetTestMonitorState(storyUSB(min(frame/framesPerReading, usbStoryReadings-1)), story)
			}),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
