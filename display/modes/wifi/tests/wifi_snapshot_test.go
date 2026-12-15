package tests_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/modes/wifi"
	"github.com/databeast/cyberhud/display/modes/wifi/source"
)

// snapshotOutputDir is the persistent directory where wifi snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("..", "snapshots")

// TestWifiStylePins guards the snapshot tests: wifi has no sub-styles, so
// each style's own panel alone must select it.
func TestWifiStylePins(t *testing.T) {
	testsnapshot.AssertSubstylePins(t, "wifi", wifi.WifiRegistryExported)
}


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

// TestWifiPNGSnapshots enumerates all registered wifi styles and generates
// a snapshot PNG for each via the full production render pipeline using the
// snapshottest framework.
// Note: On non-Linux platforms, gatherWifiState returns Unavailable state,
// which exercises the disconnected/unavailable rendering paths.
//

func TestWifiPNGSnapshots(t *testing.T) {
	styles := wifi.WifiRegistryExported.Enumerate()
	if len(styles) == 0 {
		t.Fatal("wifiRegistry contains zero styles")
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

	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			if reqs.MinWidth == 0 || reqs.MinHeight == 0 {
				t.Skip("skipping: style has unconstrained dimensions")
			}

			// Derive display category from the style name.
			category := testsnapshot.CategoryForName(s.Name())

			// Build a policy that targets the current style.
			p := source.DefaultPolicy()

			// Render through the snapshottest framework.
			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("wifi"),
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithDisplayCategory(category),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() {
					wifi.SetPolicy(source.DefaultPolicy())
					source.ResetTestWifiState()
				}),
				testsnapshot.WithPreRender(func() {
					source.SetTestWifiState(source.MockWifiData())
					wifi.SetPolicy(p)
				}),
			)

			// Verify output using the framework's verification helpers.
			testsnapshot.VerifyAll(t, pngPath, reqs.MinWidth, reqs.MinHeight)
		})
	}
}

// walkAway is the story the GIF tells, as the signal in dBm at each reading
// (0 is no network): the deck is carried away from the access point, the
// signal fades through weak until the link drops, then it is brought back
// and reconnects.
var walkAway = []int{-45, -52, -60, -67, -74, -81, -88, 0, 0, -71, -58, -47}

// storyWifi is reading i of the story.
func storyWifi(i int) source.WifiData {
	d := source.MockWifiData()
	dbm := walkAway[i]
	if dbm == 0 {
		return source.WifiData{
			InterfaceName:   d.InterfaceName,
			ConnectionState: source.Disconnected,
			StatusMessage:   "No Network",
		}
	}
	d.SignalStrength = dbm
	d.LinkQuality = min(100, max(0, 2*(dbm+100)))
	d.LinkSpeed = max(6, 867*(dbm+95)/50)
	return d
}

// TestWifiGIFSnapshots records the story on the square median panel: a link
// fading, dropping and coming back, one scripted reading every
// framesPerReading frames. Runs after the PNG test, which clears the
// snapshot directory.
func TestWifiGIFSnapshots(t *testing.T) {
	const framesPerReading = 15 // two readings a second at 33 ms frames
	const name = "color-fast-240x240"
	p := source.DefaultPolicy()
	reset := func() {
		wifi.SetPolicy(source.DefaultPolicy())
		source.ResetTestWifiState()
	}
	t.Cleanup(reset)
	testsnapshot.RenderGIFSet(t, "wifi", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(wifi.WifiRegistryExported.Enumerate(), name),
		testsnapshot.WithFrameCount(framesPerReading*len(walkAway)),
		testsnapshot.WithReset(reset),
		testsnapshot.WithPreRender(func() {
			source.SetTestWifiState(storyWifi(0))
			wifi.SetPolicy(p)
		}),
		testsnapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerReading == 0 {
				source.SetTestWifiState(storyWifi(min(frame/framesPerReading, len(walkAway)-1)))
			}
		}),
	)
}
