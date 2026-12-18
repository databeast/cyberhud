package qrcode_test

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/qrcode"
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestQRCodeStylePins guards the snapshot tests: qrcode has no sub-styles,
// so each style's own panel alone must select it.
func TestQRCodeStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "qrcode", qrcode.QRRegistryExported)
}

// scriptedPolicy is the state the snapshots show: a WiFi join code first,
// then two more, so the cycle has somewhere to go.
func scriptedPolicy(styleName string) source.Policy {
	p := source.DefaultPolicy()
	p.Codes = []source.Code{
		{Label: "Guest WiFi", Kind: source.KindWiFi, Fields: map[string]string{"ssid": "CyberNet", "password": "correct-horse-battery"}},
		{Label: "Web UI", Kind: source.KindURL, Fields: map[string]string{"url": "https://cyberhud.local"}},
		{Label: "SSH", Kind: source.KindText, Fields: map[string]string{"text": "ssh://pi@192.168.1.20"}},
	}
	return p
}

// cycleGIF records the mode cycling through its codes at the shortest dwell
// a phone can scan in: each code and its label, in turn, and back to the
// first.
func cycleGIF(name string) snapshot.GIFSpec {
	const frame = 100 * time.Millisecond
	p := scriptedPolicy(name)
	p.Dwell = source.MinDwell
	loop := time.Duration(len(p.Codes)) * p.Dwell
	return snapshot.GIFSpec{Style: name, Options: []snapshot.SnapshotOption{
		snapshot.WithFrameInterval(frame),
		snapshot.WithFrameCount(int(loop / frame)),
		snapshot.WithPreRender(func() { qrcode.SetPolicy(p) }),
	}}
}

// snapshotMode is qrcode's snapshots: every style showing the scripted codes,
// and the square median panel cycling through them as a GIF.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "qrcode",
		Styles: snapshot.FromRegistry(qrcode.QRRegistryExported),
		Reset:  func() { qrcode.SetPolicy(qrcode.DefaultPolicy()) },
		Prepare: func(s snapshot.StyleInfo) func() {
			return func() { qrcode.SetPolicy(scriptedPolicy(s.Name)) }
		},
		GIFs: []snapshot.GIFSpec{cycleGIF("color-fast-240x240")},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
