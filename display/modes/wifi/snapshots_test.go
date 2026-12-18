package wifi_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/wifi"
	"github.com/databeast/cyberhud/display/modes/wifi/source"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestWifiStylePins guards the snapshot tests: wifi has no sub-styles, so
// each style's own panel alone must select it.
func TestWifiStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "wifi", wifi.WifiRegistryExported)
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

// framesPerReading paces the story GIF: two readings a second at 33 ms frames.
const framesPerReading = 15

// snapshotMode is wifi's snapshots: every style over the mock link, and the
// story on the square median panel as a GIF: a link fading, dropping and
// coming back, one scripted reading every framesPerReading frames.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "wifi",
		Styles: snapshot.FromRegistry(wifi.WifiRegistryExported),
		Reset: func() {
			wifi.SetPolicy(source.DefaultPolicy())
			source.ResetTestWifiState()
		},
		Prepare: func(snapshot.StyleInfo) func() {
			return func() {
				source.SetTestWifiState(source.MockWifiData())
				wifi.SetPolicy(source.DefaultPolicy())
			}
		},
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(framesPerReading * len(walkAway)),
			snapshot.WithPreRender(func() {
				source.SetTestWifiState(storyWifi(0))
				wifi.SetPolicy(source.DefaultPolicy())
			}),
			snapshot.WithBeforeFrame(func(frame int) {
				if frame > 0 && frame%framesPerReading == 0 {
					source.SetTestWifiState(storyWifi(min(frame/framesPerReading, len(walkAway)-1)))
				}
			}),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
