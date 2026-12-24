package power

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
	"github.com/databeast/cyberhud/internal/snapshot"
	"github.com/databeast/cyberhud/runtime/host"
)

// fakeGauge is a LiPo cell on an ADS1115 that is discharging slowly under a
// 0.42 A load, so the battery view has a falling trend to draw.
type fakeGauge struct{ reads int }

func (g *fakeGauge) Name() string { return "ADS1115" }

func (g *fakeGauge) Close() error { return nil }

func (g *fakeGauge) Read() (source.GaugeReading, error) {
	g.reads++
	return source.GaugeReading{
		Voltage: host.Volts(4.05 - 0.003*float64(g.reads)),
		Current: 0.42, HasCurrent: true,
	}, nil
}

// fixtureSampler is a Pi that is in trouble: undervoltage and throttling
// right now, an earlier undervoltage that recovered, and two USB faults from
// the same hub port in the last minutes. The kernel log arrives with the
// first reading, as the whole ring buffer does on a real host.
func fixtureSampler() source.Sampler {
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	n := 0
	return func() source.Reading {
		n++
		r := source.Reading{
			At:          at.Add(time.Duration(n) * source.SampleInterval),
			HasThrottle: true,
			Throttle:    0x50005,
			LogReadable: true,
		}
		if n == 1 {
			rec := func(ago time.Duration, msg string) host.KernelRecord {
				return host.KernelRecord{When: r.At.Add(-ago), Message: msg}
			}
			r.Records = []host.KernelRecord{
				rec(6*time.Minute, "hwmon hwmon1: Undervoltage detected!"),
				rec(5*time.Minute, "hwmon hwmon1: Voltage normalised"),
				rec(95*time.Second, "usb usb1-port2: over-current condition"),
				rec(80*time.Second, "usb 1-1.2: device descriptor read/64, error -71"),
				rec(20*time.Second, "hwmon hwmon1: Undervoltage detected!"),
			}
		}
		return r
	}
}

// useFixture installs the scripted host and a settled history: the cell has
// been read for a minute and a half.
func useFixture(sub string) {
	p := DefaultPolicy()
	p.Substyle = sub
	SetPolicy(p)
	source.Deactivate() // only the test takes readings
	source.SetSampler(fixtureSampler())
	source.SetGauge(&fakeGauge{})
	source.Advance(45)
}

// TestPowerStylePins guards the snapshot test: each style must be the one
// selected on its own panel, so its snapshot shows it.
func TestPowerStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "power", powerRegistry)
}

func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "power",
		Styles: snapshot.FromRegistry(powerRegistry),
		Reset: func() {
			SetPolicy(DefaultPolicy())
			source.Deactivate()
		},
		Prepare: func(s snapshot.StyleInfo) func() {
			return func() { useFixture(s.Substyle) }
		},
		// Long enough on a fast panel for the entrance to settle: the brackets
		// extended and the headline resolved. A slow panel draws one frame.
		Options: snapshot.FramesByRefresh(60, 1),
		GIFs: []snapshot.GIFSpec{
			// color-fast-240x240 is the docs hero and the sizzle reel's clip.
			storyGIF("color-fast-240x240", "", nil),
			storyGIF("color-fast-240x240-rails", source.SubRails, nil),
			storyGIF("color-fast-240x240-battery", source.SubBattery, &chargingGauge{}),
			storyGIF("grayscale-fast-128x128", "", nil),
			storyGIF("mono-fast-128x64", "", nil),
		},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

// storyReadings is the length of the story, in readings, and framesPerReading
// how many frames show each one.
const (
	storyReadings    = 70
	framesPerReading = 3
)

// storySampler plays the story of a Pi's supply failing and recovering, one
// reading per call: healthy for 30 readings, an undervoltage with throttling
// from 30 (its kernel message arrives with it), and from 60 recovered, with
// the since-boot flags left set.
func storySampler() source.Sampler {
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	n := 0
	return func() source.Reading {
		i := n
		n++
		r := source.Reading{
			At:          at.Add(time.Duration(i) * source.SampleInterval),
			HasThrottle: true,
			LogReadable: true,
		}
		switch {
		case i >= 60:
			r.Throttle = 0x50000
		case i >= 30:
			r.Throttle = 0x50005
		}
		switch i {
		case 30:
			r.Records = []host.KernelRecord{{When: r.At, Message: "hwmon hwmon1: Undervoltage detected!"}}
		case 60:
			r.Records = []host.KernelRecord{{When: r.At, Message: "hwmon hwmon1: Voltage normalised"}}
		}
		return r
	}
}

// chargingGauge is a LiPo cell on charge: its voltage climbs with every
// reading, so the battery view shows a rising trend and a filling segment.
type chargingGauge struct{ reads int }

func (g *chargingGauge) Name() string { return "MAX17048" }
func (g *chargingGauge) Close() error { return nil }

func (g *chargingGauge) Read() (source.GaugeReading, error) {
	g.reads++
	return source.GaugeReading{Voltage: host.Volts(3.70 + 0.004*float64(g.reads))}, nil
}

// storyGIF records the story on the named style, drawing the given sub-style,
// with gauge (nil for none) wired in as the battery.
func storyGIF(name, sub string, gauge source.Gauge) snapshot.GIFSpec {
	return snapshot.GIFSpec{Style: name, Options: []snapshot.SnapshotOption{
		snapshot.WithFrameCount(framesPerReading * (storyReadings - 1)),
		snapshot.WithPreRender(func() {
			p := DefaultPolicy()
			p.Substyle = sub
			SetPolicy(p)
			source.Deactivate()
			source.SetSampler(storySampler()) // reading 0
			source.SetGauge(gauge)
		}),
		snapshot.WithBeforeFrame(func(frame int) {
			if frame%framesPerReading == 1 {
				source.Advance(1)
			}
		}),
	}}
}

// spriteLabels is the labels of a view's sprites.
func spriteLabels(vd style.ViewData) map[string]bool {
	out := map[string]bool{}
	for _, s := range vd.Sprites {
		out[s.Label] = true
	}
	return out
}

// TestFlourishPresent checks the decoration lands where the panel has room
// for it, and only there: a roomy color panel gets the glyph, the pips and the
// brackets, the battery view adds its graph, and a strip too small for any
// of it gets none.
func TestFlourishPresent(t *testing.T) {
	t.Cleanup(func() { SetPolicy(DefaultPolicy()); source.Deactivate() })
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	render := func(name string, w, h int, sub string) style.ViewData {
		useFixture(sub)
		hints := snapshot.SnapshotHints(t, name, w, h)
		a := &animator{}
		buildViewFrom(hints, source.Latest(), GetPolicy(), at, a)
		// Three seconds on, the entrance has played and the blink is lit.
		return buildViewFrom(hints, source.Latest(), GetPolicy(), at.Add(3*time.Second), a)
	}

	got := spriteLabels(render("color-fast-240x240", 240, 240, ""))
	for _, want := range []string{"power-headline", "power-glyph", "power-pips", "greeble-brackets", "power-row-1"} {
		if !got[want] {
			t.Errorf("overview on 240x240 is missing %q: %v", want, got)
		}
	}

	got = spriteLabels(render("color-fast-240x240-battery", 240, 240, source.SubBattery))
	for _, want := range []string{"power-glyph", "power-pips", "power-trend"} {
		if !got[want] {
			t.Errorf("battery on 240x240 is missing %q: %v", want, got)
		}
	}

	got = spriteLabels(render("mono-fast-128x32", 128, 32, ""))
	for _, banned := range []string{"power-glyph", "power-pips", "greeble-brackets"} {
		if got[banned] {
			t.Errorf("overview on a 128x32 strip has %q, which does not fit", banned)
		}
	}
	if !got["power-headline"] {
		t.Errorf("overview on a 128x32 strip lost its headline: %v", got)
	}
}

// TestEveryResolutionAndCapability enforces the house rule that a mode styles
// every panel size at every capability, for the overview and each sub-style.
func TestEveryResolutionAndCapability(t *testing.T) {
	const sizes, capabilities = 29, 6
	subs := append([]string{""}, powerRegistry.Substyles()...)
	counts := map[string]int{}
	for _, s := range snapshot.FromRegistry(powerRegistry) {
		counts[s.Substyle]++
	}
	for _, sub := range subs {
		if counts[sub] != sizes*capabilities {
			t.Errorf("sub-style %q has %d styles, want %d", sub, counts[sub], sizes*capabilities)
		}
	}
}
