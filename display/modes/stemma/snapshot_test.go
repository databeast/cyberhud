package stemma_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/stemma"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// TestStemmaSubstylePins guards the snapshot tests: pinning a style's
// sub-style on its own panel must draw that style.
func TestStemmaSubstylePins(t *testing.T) {
	t.Cleanup(func() { stemma.SetPolicy(stemma.DefaultPolicy()) })
	testsnapshot.AssertPins(t, testsnapshot.PinnedStyles(stemma.StemmaRegistryEnumerate()), func(h textlayout.TextHints, sub string) string {
		stemma.SetPolicy(stemma.Policy{Substyle: sub})
		return stemma.BuildView(nil, h, nil, nil).StyleReport.Name
	})
}

// snapshotOutputDir is the persistent directory where stemma snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")


// TestStemmaPNGSnapshots enumerates all registered stemma styles and generates
// a snapshot PNG for each through the full production pipeline via the
// testsnapshot framework.
//
// Each style is rendered at its own declared resolution and on a panel of its
// own capability (1-bit, grayscale or color), fed by a test scanner holding a
// fixed set of devices, so the PNG shows what that panel shows.
func TestStemmaPNGSnapshots(t *testing.T) {
	styles := stemma.StemmaRegistryEnumerate()
	if len(styles) < 116 {
		t.Fatalf("expected 116+ stemma styles, got %d", len(styles))
	}

	// Ensure the output directory exists and is clean.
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

			// Build a policy that targets the current style.
			p := stemma.DefaultPolicy()
			p.Substyle = style.SubstyleOf(s.Name())
			scanner := source.NewTestScanner(
				&source.Device{Bus: "/dev/i2c-1", Addr: 0x3C, Name: "SSD1306 OLED display (128x64)", Present: true},
				&source.Device{Bus: "/dev/i2c-1", Addr: 0x76, Name: "BME280/BMP280 env sensor", Present: true},
				&source.Device{Bus: "/dev/i2c-3", Addr: 0x44, Name: "SHT30/SHT31 humidity sensor", Present: false},
				&source.Device{Bus: "/dev/i2c-3", Addr: 0x29, Name: "TSL2591 light sensor", Present: true},
				&source.Device{Bus: "/dev/i2c-6", Addr: 0x68, Name: "MPU6050 motion sensor", Present: true},
			)
			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithMode("stemma"),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithDisplayCategory(testsnapshot.CategoryForName(s.Name())),
				testsnapshot.WithScanner(scanner),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithPreRender(func() {
					stemma.SetPolicy(p)
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, reqs.MinWidth, reqs.MinHeight)
		})
	}
}

// hotplug is the story the GIF tells, one bus scan per reading of what each
// bus answers on: a humidity sensor is plugged into the second bus, the env
// sensor's cable is pulled from the first, then pushed back in.
var hotplug = []map[string][]uint16{
	{"/dev/i2c-1": {0x3C, 0x76}, "/dev/i2c-3": {0x29}},
	{"/dev/i2c-1": {0x3C, 0x76}, "/dev/i2c-3": {0x29}},
	{"/dev/i2c-1": {0x3C, 0x76}, "/dev/i2c-3": {0x29, 0x44}},
	{"/dev/i2c-1": {0x3C, 0x76}, "/dev/i2c-3": {0x29, 0x44}},
	{"/dev/i2c-1": {0x3C}, "/dev/i2c-3": {0x29, 0x44}},
	{"/dev/i2c-1": {0x3C}, "/dev/i2c-3": {0x29, 0x44}},
	{"/dev/i2c-1": {0x3C}, "/dev/i2c-3": {0x29, 0x44}},
	{"/dev/i2c-1": {0x3C, 0x76}, "/dev/i2c-3": {0x29, 0x44}},
	{"/dev/i2c-1": {0x3C, 0x76}, "/dev/i2c-3": {0x29, 0x44}},
	{"/dev/i2c-1": {0x3C, 0x76}, "/dev/i2c-3": {0x29, 0x44}},
}

// TestStemmaGIFSnapshots records the hot-plug story on the square median
// panel, one scripted scan of every bus each framesPerReading frames. Runs
// after the PNG test, which clears the snapshot directory.
func TestStemmaGIFSnapshots(t *testing.T) {
	const framesPerReading = 15 // two scans a second at 33 ms frames
	const name = "color-fast-240x240"
	p := stemma.DefaultPolicy()
	p.Substyle = style.SubstyleOf(name)
	scanner := source.NewTestScanner(
		&source.Device{Bus: "/dev/i2c-1", Addr: 0x3C, Name: "SSD1306 OLED display (128x64)", Present: true},
		&source.Device{Bus: "/dev/i2c-1", Addr: 0x76, Name: "BME280/BMP280 env sensor", Present: true},
		&source.Device{Bus: "/dev/i2c-3", Addr: 0x29, Name: "TSL2591 light sensor", Present: true},
	)
	scan := func(i int) {
		for bus, found := range hotplug[i] {
			scanner.ScanForTest(bus, found...)
		}
	}
	testsnapshot.RenderGIFSet(t, "stemma", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(stemma.StemmaRegistryEnumerate(), name),
		testsnapshot.WithFrameCount(framesPerReading*len(hotplug)),
		testsnapshot.WithScanner(scanner),
		testsnapshot.WithPreRender(func() {
			stemma.SetPolicy(p)
			scan(0)
		}),
		testsnapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerReading == 0 {
				scan(min(frame/framesPerReading, len(hotplug)-1))
			}
		}),
	)
}
