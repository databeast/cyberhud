package stemma_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/stemma"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestStemmaSubstylePins guards the snapshot tests: pinning a style's
// sub-style on its own panel must draw that style.
func TestStemmaSubstylePins(t *testing.T) {
	t.Cleanup(func() { stemma.SetPolicy(stemma.DefaultPolicy()) })
	snapshot.AssertPins(t, snapshot.FromStyles(stemma.StemmaRegistryEnumerate()), func(h textlayout.TextHints, sub string) string {
		stemma.SetPolicy(stemma.Policy{Substyle: sub})
		return stemma.BuildView(nil, h, nil, nil).StyleReport.Name
	})
}

// stillScanner is a test scanner holding the fixed devices the stills show.
func stillScanner() *source.Scanner {
	return source.NewStaticScanner(
		&source.Device{Bus: "/dev/i2c-1", Addr: 0x3C, Name: "SSD1306 OLED display (128x64)", Present: true},
		&source.Device{Bus: "/dev/i2c-1", Addr: 0x76, Name: "BME280/BMP280 env sensor", Present: true},
		&source.Device{Bus: "/dev/i2c-3", Addr: 0x44, Name: "SHT30/SHT31 humidity sensor", Present: false},
		&source.Device{Bus: "/dev/i2c-3", Addr: 0x29, Name: "TSL2591 light sensor", Present: true},
		&source.Device{Bus: "/dev/i2c-6", Addr: 0x68, Name: "MPU6050 motion sensor", Present: true},
	)
}

// framesPerReading paces the hot-plug GIF: two scans a second at 33 ms frames.
const framesPerReading = 15

// snapshotMode is stemma's snapshots: every style on a panel of its own
// capability, fed a fresh scanner of fixed devices, and the hot-plug story on
// the square median panel as a GIF, one scripted scan of every bus each
// framesPerReading frames.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "stemma",
		Styles: snapshot.FromStyles(stemma.StemmaRegistryEnumerate()),
		// The scanner is installed before the mode activates, as the shared
		// scanner the instance takes; each still gets a fresh one.
		Reset: func() { source.UseScanner(stillScanner()) },
		Prepare: func(s snapshot.StyleInfo) func() {
			p := stemma.DefaultPolicy()
			p.Substyle = s.Substyle
			return func() { stemma.SetPolicy(p) }
		},
		GIFs: []snapshot.GIFSpec{hotplugGIF("color-fast-240x240")},
	}
}

// useHardwareScanner puts back the scanner that probes the I2C buses.
func useHardwareScanner() { source.UseScanner(nil) }

func TestSnapshotsPNG(t *testing.T) {
	if n := len(stemma.StemmaRegistryEnumerate()); n < 116 {
		t.Fatalf("expected 116+ stemma styles, got %d", n)
	}
	t.Cleanup(useHardwareScanner)
	snapshot.Run(t, snapshotMode())
}

func TestSnapshotsGIF(t *testing.T) {
	t.Cleanup(useHardwareScanner)
	snapshot.RunGIFs(t, snapshotMode())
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

// hotplugGIF records the hot-plug story on the named plain style.
func hotplugGIF(name string) snapshot.GIFSpec {
	p := stemma.DefaultPolicy()
	p.Substyle = ""
	scanner := source.NewStaticScanner(
		&source.Device{Bus: "/dev/i2c-1", Addr: 0x3C, Name: "SSD1306 OLED display (128x64)", Present: true},
		&source.Device{Bus: "/dev/i2c-1", Addr: 0x76, Name: "BME280/BMP280 env sensor", Present: true},
		&source.Device{Bus: "/dev/i2c-3", Addr: 0x29, Name: "TSL2591 light sensor", Present: true},
	)
	scan := func(i int) {
		for bus, found := range hotplug[i] {
			scanner.Record(bus, found...)
		}
	}
	return snapshot.GIFSpec{Style: name, Options: []snapshot.SnapshotOption{
		snapshot.WithFrameCount(framesPerReading * len(hotplug)),
		snapshot.WithReset(func() { source.UseScanner(scanner) }),
		snapshot.WithPreRender(func() {
			stemma.SetPolicy(p)
			scan(0)
		}),
		snapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerReading == 0 {
				scan(min(frame/framesPerReading, len(hotplug)-1))
			}
		}),
	}}
}
