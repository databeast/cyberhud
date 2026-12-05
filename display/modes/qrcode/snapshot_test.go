package qrcode_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/qrcode"
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/style"
)

// snapshotOutputDir is the persistent directory where qrcode snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")

// categoryFromCapability maps a style's declared hardware Capability to the
// testsnapshot.DisplayCategory its PNG is rendered as.
func categoryFromCapability(cap style.Capability) testsnapshot.DisplayCategory {
	switch cap {
	case style.MonoSlow:
		return testsnapshot.CategoryEink
	case style.MonoFast:
		return testsnapshot.CategoryMono
	case style.GrayscaleSlow, style.GrayscaleFast:
		return testsnapshot.CategoryGrayscale
	default:
		return testsnapshot.CategoryColor
	}
}

// scriptedPolicy is the state the snapshots show: a WiFi join code first,
// then two more, so the cycle has somewhere to go.
func scriptedPolicy(styleName string) source.Policy {
	p := source.DefaultPolicy()
	p.Style = styleName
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
				testsnapshot.WithDisplayCategory(categoryFromCapability(reqs.Capability)),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() { qrcode.SetPolicy(qrcode.DefaultPolicy()) }),
				testsnapshot.WithPreRender(func() { qrcode.SetPolicy(scriptedPolicy(s.Name())) }),
			)
			testsnapshot.VerifyAll(t, pngPath, reqs.MinWidth, reqs.MinHeight)
		})
	}
}
