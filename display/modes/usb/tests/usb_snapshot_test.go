package tests_test

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/modes/usb"
	"github.com/databeast/cyberhud/display/modes/usb/source"
	"github.com/databeast/cyberhud/display/style"
)

// TestUSBSubstylePins guards the snapshot tests: pinning a style's sub-style
// on its own panel must select that style.
func TestUSBSubstylePins(t *testing.T) {
	testsnapshot.AssertSubstylePins(t, "usb", usb.UsbRegistry)
}

// snapshotOutputDir is the persistent directory where usb snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("..", "snapshots")


// cleanDirContents removes every entry inside dir without removing dir itself.
// This avoids the Windows "device or resource busy" failure that os.RemoveAll
// hits when an external process (e.g. an IDE file watcher) holds an open handle
// on the directory, while still leaving the directory empty for a fresh run.
func cleanDirContents(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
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

// stubIconGetter provides a minimal icon getter for USB device status icons.
// It returns a small 8x8 colored image for any requested icon name.
func stubIconGetter(name string) (image.Image, bool) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{R: 0, G: 200, B: 0, A: 255})
		}
	}
	return img, true
}

// TestUSBPNGSnapshots enumerates all registered usb styles and generates
// a snapshot PNG for each through the full production pipeline via the
// snapshottest framework.
//
// Each style is rendered at its OWN declared panel size (reqs.MinWidth ×
// reqs.MinHeight) with the display category derived from its name prefix, so
// the full / compact / minimal layout branches and every aspect ratio are
// actually exercised. The WithIconGetter option provides USB device status
// icons, and WithPreRender seeds the monitor state with a deterministic USB
// device snapshot.
func TestUSBPNGSnapshots(t *testing.T) {
	styles := usb.UsbRegistryEnumerate()
	if len(styles) == 0 {
		t.Fatal("usbRegistry contains zero styles")
	}

	// Ensure the output directory exists and is clean. Clear the directory's
	// CONTENTS rather than removing the directory itself: on Windows an IDE file
	// watcher commonly holds an open handle on the dir, which makes RemoveAll on
	// the directory fail with "device or resource busy" even though every file
	// inside can be deleted. Clearing contents preserves the "start clean" intent
	// while staying resilient to that watcher lock.
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}
	if err := cleanDirContents(snapshotOutputDir); err != nil {
		t.Fatalf("failed to clean snapshot output directory: %v", err)
	}

	// Prepare deterministic USB device state.
	snap := testUSBSnapshot()

	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			if reqs.MinWidth == 0 || reqs.MinHeight == 0 {
				t.Skip("skipping: style has unconstrained dimensions")
			}

			// Derive display category from the style name prefix.
			category := testsnapshot.CategoryForName(s.Name())

			// Build a policy that targets the current style.
			p := usb.DefaultPolicy()
			p.Substyle = style.SubstyleOf(s.Name())

			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithMode("usb"),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithDisplayCategory(category),
				testsnapshot.WithIconGetter(stubIconGetter),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithPreRender(func() {
					usb.SetTestMonitorState(snap, p)
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, reqs.MinWidth, reqs.MinHeight)
		})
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

// TestUSBGIFSnapshots records the story on the square median panel, one
// scripted reading every framesPerReading frames. Runs after the PNG test,
// which clears the snapshot directory.
func TestUSBGIFSnapshots(t *testing.T) {
	const framesPerReading = 15 // two readings a second at 33 ms frames
	const name = "color-fast-240x240"
	p := usb.DefaultPolicy()
	p.Substyle = style.SubstyleOf(name)
	testsnapshot.RenderGIFSet(t, "usb", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(usb.UsbRegistryEnumerate(), name),
		testsnapshot.WithFrameCount(framesPerReading*usbStoryReadings),
		testsnapshot.WithIconGetter(stubIconGetter),
		testsnapshot.WithPreRender(func() { usb.SetTestMonitorState(storyUSB(0), p) }),
		testsnapshot.WithBeforeFrame(func(frame int) {
			// Re-seeding every frame also keeps the mode from rescanning the
			// host's own USB tree mid-story.
			usb.SetTestMonitorState(storyUSB(min(frame/framesPerReading, usbStoryReadings-1)), p)
		}),
	)
}
