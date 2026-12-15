package qrcode_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/qrcode"
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
)

// snapshotOutputDir is the persistent directory where qrcode snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")

// TestQRCodeStylePins guards the snapshot tests: qrcode has no sub-styles,
// so each style's own panel alone must select it.
func TestQRCodeStylePins(t *testing.T) {
	testsnapshot.AssertSubstylePins(t, "qrcode", qrcode.QRRegistryExported)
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

// TestQRCodePNGSnapshots enumerates every registered qrcode style and renders
// a snapshot PNG for each through the full production render pipeline.
func TestQRCodePNGSnapshots(t *testing.T) {
	styles := qrcode.QRRegistryExported.Enumerate()
	if len(styles) == 0 {
		t.Fatal("qrRegistry contains zero styles")
	}
	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("failed to clean snapshot output directory: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}

	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			if reqs.MinWidth == 0 || reqs.MinHeight == 0 {
				t.Skip("skipping: style has unconstrained dimensions")
			}
			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("qrcode"),
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithDisplayCategory(testsnapshot.CategoryFor(reqs.Capability)),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() { qrcode.SetPolicy(qrcode.DefaultPolicy()) }),
				testsnapshot.WithPreRender(func() { qrcode.SetPolicy(scriptedPolicy(s.Name())) }),
			)
			testsnapshot.VerifyAll(t, pngPath, reqs.MinWidth, reqs.MinHeight)
		})
	}
}

// gifStyle is the style animated: the square median panel.
const gifStyle = "color-fast-240x240"

// TestQRCodeGIFSnapshots records the mode cycling through its codes at the
// shortest dwell a phone can scan in: each code and its label, in turn, and
// back to the first. Runs after the PNG test, which clears the snapshot
// directory.
func TestQRCodeGIFSnapshots(t *testing.T) {
	const frame = 100 * time.Millisecond
	p := scriptedPolicy(gifStyle)
	p.Dwell = source.MinDwell
	loop := time.Duration(len(p.Codes)) * p.Dwell
	t.Cleanup(func() { qrcode.SetPolicy(qrcode.DefaultPolicy()) })
	testsnapshot.RenderGIFSet(t, "qrcode", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(qrcode.QRRegistryExported.Enumerate(), gifStyle),
		testsnapshot.WithFrameInterval(frame),
		testsnapshot.WithFrameCount(int(loop/frame)),
		testsnapshot.WithReset(func() { qrcode.SetPolicy(qrcode.DefaultPolicy()) }),
		testsnapshot.WithPreRender(func() { qrcode.SetPolicy(p) }),
	)
}
