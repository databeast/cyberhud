package clock

import (
	"image"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/clock/styles"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

const odometerStyleName = "color-fast-320x240-odometer"

func odometerHints() textlayout.TextHints {
	h := textlayout.DefaultTextHints(image.Rect(0, 0, 320, 240))
	h.Capability = textlayout.CapColorFast
	return h
}

func withPolicy(t *testing.T, name string) {
	t.Helper()
	p := testPolicy()
	p.Substyle = style.SubstyleOf(name)
	SetPolicy(p)
	t.Cleanup(func() { SetPolicy(DefaultPolicy()) })
}

func TestOdometerStyleSetsCadence(t *testing.T) {
	withPolicy(t, odometerStyleName)
	if got := activeCadence(); got != styles.OdometerCadence {
		t.Errorf("odometer cadence = %v, want %v", got, styles.OdometerCadence)
	}
	if got := (tickRate{}).PreferredTickInterval(); got != styles.OdometerCadence {
		t.Errorf("odometer tick = %v, want %v", got, styles.OdometerCadence)
	}

	withPolicy(t, "color-fast-320x240")
	if got := activeCadence(); got != 0 {
		t.Errorf("plain style cadence = %v, want 0", got)
	}
	if got := (tickRate{}).PreferredTickInterval(); got != time.Second {
		t.Errorf("plain style tick = %v, want 1s", got)
	}
}

func TestOdometerCacheKeyChangesOnlyWhileRolling(t *testing.T) {
	withPolicy(t, odometerStyleName)
	base := time.Date(2024, 1, 15, 14, 30, 5, 0, time.UTC)

	if RenderCacheKey(base) != RenderCacheKey(base.Add(500*time.Millisecond)) {
		t.Error("key changed between frames while the wheels hold still")
	}
	a := RenderCacheKey(base.Add(780 * time.Millisecond))
	b := RenderCacheKey(base.Add(830 * time.Millisecond))
	if a == b {
		t.Error("key did not change between frames while the wheels turn")
	}
}

func TestOdometerPlainStyleKeyIgnoresSubSecond(t *testing.T) {
	withPolicy(t, "color-fast-320x240")
	base := time.Date(2024, 1, 15, 14, 30, 5, 0, time.UTC)
	if RenderCacheKey(base.Add(780*time.Millisecond)) != RenderCacheKey(base.Add(830*time.Millisecond)) {
		t.Error("plain style re-rendered inside a second")
	}
}

func TestOdometerBuildPlacesWheelsAndRolls(t *testing.T) {
	withPolicy(t, odometerStyleName)
	hints := odometerHints()

	settled := time.Date(2024, 1, 15, 14, 30, 5, 0, time.UTC)
	vd := BuildView(settled, hints)
	if len(vd.Sprites) < 3 {
		t.Fatalf("got %d sprites, want a wheel group each for hours, minutes and seconds", len(vd.Sprites))
	}
	if vd.Items[0] != "" {
		t.Errorf("time row text = %q, want it left to the wheels", vd.Items[0])
	}

	rolling := time.Date(2024, 1, 15, 14, 30, 59, 990_000_000, time.UTC)
	rv := BuildView(rolling, hints)
	if len(rv.Sprites) != len(vd.Sprites) {
		t.Errorf("sprite count changed mid-roll: %d vs %d", len(rv.Sprites), len(vd.Sprites))
	}
}
