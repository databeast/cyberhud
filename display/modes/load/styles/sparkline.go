package styles

import (
	"image"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
	scolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/widgets"
)

// Alarm pulse: while the machine is in alarm, the sparkline's brightness
// swings between pulseFloor and full, once per pulsePeriod.
const (
	pulsePeriod = 1200 * time.Millisecond
	pulseFloor  = 0.55
)

// sparkline draws the whole-machine load history as a filled area graph in
// bounds: one column slot per reading over source.HistoryWindow, newest at
// the right edge, each column filled from the bottom to that reading's load,
// on the dark track. It is one color, the sustained severity color, shaded
// from shadeFloor at the bottom to full at the top, with a full-color crest
// line (1-bit panels get a flat fill). While the machine is in alarm on a
// panel that can show it, the brightness pulses.
func sparkline(mach source.Machine, bounds image.Rectangle, ctx style.StyleContext, isColor bool) *widgets.Sprite {
	w, h := bounds.Dx(), bounds.Dy()
	if w < 1 || h < 1 {
		return nil
	}
	col := loadColor(mach.Severity, isColor)
	shaded := ctx.Cap() >= style.GrayscaleSlow
	if mach.Alarm && shaded {
		col = scolor.Scale(col, pulse(ctx.FrameTime()))
	}

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, trackBG)
		}
	}

	slots := max(1, int(source.HistoryWindow/source.SampleInterval))
	hist := mach.History
	missing := slots - len(hist) // the history fills in from the right
	for x := 0; x < w; x++ {
		i := x*slots/w - missing
		if i < 0 || i >= len(hist) {
			continue
		}
		fill := int(math.Round(math.Max(0, math.Min(1, hist[i])) * float64(h)))
		for k := 0; k < fill; k++ {
			y := h - 1 - k
			c := col
			if shaded && k < fill-1 {
				// Bottom of the panel band at shadeFloor, top at full.
				t := float64(h-1-y) / float64(max(1, h-1))
				c = scolor.Scale(col, shadeFloor+(1-shadeFloor)*t)
			}
			img.SetRGBA(x, y, c)
		}
	}
	return &widgets.Sprite{Image: img, Place: widgets.At(bounds.Min), Label: "machine-load"}
}

// pulse is the alarm brightness factor at instant t: a smooth swing between
// pulseFloor and 1. The zero instant (slow panels, settled frames) is full
// brightness.
func pulse(t time.Time) float64 {
	if t.IsZero() {
		return 1
	}
	phase := float64(t.UnixNano()%int64(pulsePeriod)) / float64(pulsePeriod)
	return pulseFloor + (1-pulseFloor)*(0.5+0.5*math.Cos(2*math.Pi*phase))
}
