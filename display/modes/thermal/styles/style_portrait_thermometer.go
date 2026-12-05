package styles

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/gradient"
	"github.com/databeast/cyberhud/display/widgets/led"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
)

// Thermometer proportions.
const (
	thermoTubeMaxW   = 40 // widest tube, in pixels
	thermoTubeMinW   = 6  // narrowest tube, in pixels
	thermoBulbMax    = 64 // the led widget's largest diameter
	thermoTrackDim   = 0.3
	thermoStopSample = 16 // gradient stops sampled per bar
)

// buildPortraitThermometerStyle renders a thermometer for the hottest zone
// (lowest zone ID on a tie), scaled to that zone's effective critical point.
// It is the shared BuildFn used by per-resolution styles that want the thermometer layout.
func buildPortraitThermometerStyle(snapshot source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	if len(snapshot.Zones) == 0 {
		return style.ViewData{Items: []string{"no thermal data"}}
	}
	hottest := snapshot.Zones[0]
	for _, z := range snapshot.Zones[1:] {
		if z.TempC > hottest.TempC || (z.TempC == hottest.TempC && z.ZoneID < hottest.ZoneID) {
			hottest = z
		}
	}
	crit := effectiveCritical(hottest, float64(pol.CritThreshold))
	return thermometerView(ctx, hottest.TempC, float64(pol.WarnThreshold), crit, pol.Unit, "portrait-thermometer")
}

// thermometerView draws a vertical thermometer for one reading: the reading
// on top in the largest font that fits, a tube whose scale runs from 0 at the
// bulb to crit at the top, and a bulb in the reading's severity color.
//
// The tube carries the thermal scale as a gradient anchored to the thresholds
// (green at 0, amber at warn, red at crit). The empty part of the tube shows
// the scale dimmed, so the warning band is visible before the reading reaches
// it; the liquid shows the same scale at full strength.
func thermometerView(ctx style.StyleContext, tempC, warn, crit float64, unit, label string) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 5})

	ox, oy := bridge.ContentOrigin()
	width := bridge.AvailableContentWidth()
	height := bridge.AvailableContentHeight()

	if crit <= 0 {
		crit = 100.0
	}
	fill := fillProportion(tempC, crit)
	sev := severity(tempC, warn, crit)
	scale := thermalScaleStops(warn, crit)

	tempLabel := formatTemp(tempC, unit)
	vd := style.ViewData{
		PaddingPct: 5,
		Items:      []string{tempLabel},
		Colors:     []color.Color{severityColorRGBA(sev)},
	}
	block := fitTextBlock(ctx, bridge, vd.Items, 0, tiercatalog.TierHuge, blockTop)
	block.apply(&vd)
	vd.LineOffsets = []layout.TTYX{block.centerX(tempLabel)}

	// Tube and bulb sizes.
	tubeW := clampInt(width/5, thermoTubeMinW, thermoTubeMaxW)
	bulbD := clampInt(tubeW*8/5, tubeW, thermoBulbMax)
	if bulbD > width {
		bulbD = width
	}

	cx := ox + width/2
	gap := clampInt(height/40, 2, 8)

	// Bulb sits at the bottom of the content area; the tube runs from below
	// the label down to the bulb's center, its lower end hidden behind the bulb.
	bulbCY := oy + height - bulbD/2
	tubeTop := block.blockBottom() + gap
	if tubeTop < oy {
		tubeTop = oy
	}
	tubeBottom := bulbCY
	tubeX := cx - tubeW/2
	if tubeBottom-tubeTop < tubeW {
		tubeTop = tubeBottom - tubeW
	}

	// The scale runs from the bulb's top edge (0) to the tube's top cap
	// center (critical).
	scaleZeroY := bulbCY - bulbD/2
	scaleTopY := tubeTop + tubeW/2
	scaleLen := scaleZeroY - scaleTopY
	if scaleLen < 1 {
		scaleLen = 1
	}
	// absAt maps a pixel row to its position on the thermal scale.
	absAt := func(y float64) float64 { return (float64(scaleZeroY) - y) / float64(scaleLen) }

	// Track: the whole tube, scale dimmed.
	trackBounds := image.Rect(tubeX, tubeTop, tubeX+tubeW, tubeBottom)
	if track := progressbar.Render(progressbar.Config{
		Style:       progressbar.Linear,
		Orientation: progressbar.OrientVertical,
		Value:       1.0,
		Bounds:      trackBounds,
		Foreground:  severityColorRGBA(0),
		RoundedCaps: true,
		Gradient:    &progressbar.GradientFill{Stops: sampleScale(scale, trackBounds, absAt, thermoTrackDim)},
	}); track != nil {
		track.Label = label + "-track"
		vd.Sprites = append(vd.Sprites, *track)
	}

	// Liquid: from the bulb up to the reading, scale at full strength. The
	// rounded top cap is the meniscus, centered on the reading's level.
	levelY := scaleZeroY - int(fill*float64(scaleLen))
	liquidTop := levelY - tubeW/2
	if liquidTop < tubeTop {
		liquidTop = tubeTop
	}
	liquidBounds := image.Rect(tubeX, liquidTop, tubeX+tubeW, tubeBottom)
	if liquid := progressbar.Render(progressbar.Config{
		Style:       progressbar.Linear,
		Orientation: progressbar.OrientVertical,
		Value:       1.0,
		Bounds:      liquidBounds,
		Foreground:  severityColorRGBA(sev),
		RoundedCaps: true,
		Gradient:    &progressbar.GradientFill{Stops: sampleScale(scale, liquidBounds, absAt, 1.0)},
	}); liquid != nil {
		liquid.Label = label + "-bar"
		vd.Sprites = append(vd.Sprites, *liquid)
	}

	// Bulb, in the reading's severity color, glowing.
	if bulb := led.Render(led.Config{
		Shape:       led.Circle,
		State:       led.On,
		Brightness:  -1.0,
		Diameter:    bulbD,
		Bounds:      image.Rectangle{Min: image.Pt(cx-bulbD/2, bulbCY-bulbD/2)},
		Foreground:  severityColorRGBA(sev),
		GlowEnabled: true,
	}); bulb != nil {
		bulb.Label = label + "-bulb"
		vd.Sprites = append(vd.Sprites, *bulb)
	}

	return vd
}

// thermalScaleStops is the thermal scale as gradient stops on [0, 1], where 0
// is 0 degrees and 1 is the critical threshold: the normal color at 0, the
// warning color at the warning threshold, and the critical color at critical.
func thermalScaleStops(warn, crit float64) []gradient.ColorStop {
	w := 0.0
	if crit > 0 {
		w = warn / crit
	}
	if w < 0 {
		w = 0
	}
	if w > 1 {
		w = 1
	}
	return []gradient.ColorStop{
		{Position: 0, Color: severityColorRGBA(0)},
		{Position: w, Color: severityColorRGBA(1)},
		{Position: 1, Color: severityColorRGBA(2)},
	}
}

// sampleScale converts the absolute thermal scale into progressbar stops for a
// vertical bar occupying bounds. A progressbar gradient runs 0 at the bar's
// bottom to 1 at its top, so each sampled row is mapped through absAt (pixel row
// to scale position) and colored from the scale, scaled by brightness.
func sampleScale(scale []gradient.ColorStop, bounds image.Rectangle, absAt func(y float64) float64, brightness float64) []gradient.ColorStop {
	h := bounds.Dy()
	if h < 2 {
		return nil
	}
	n := thermoStopSample
	stops := make([]gradient.ColorStop, 0, n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n-1)
		y := float64(bounds.Max.Y-1) - t*float64(h-1)
		c := scaleColorAt(scale, absAt(y))
		stops = append(stops, gradient.ColorStop{Position: t, Color: dimRGBA(c, brightness)})
	}
	return stops
}

// scaleColorAt interpolates the scale's color at position p, clamped to the
// first and last stops.
func scaleColorAt(stops []gradient.ColorStop, p float64) color.RGBA {
	if p <= stops[0].Position {
		return stops[0].Color
	}
	for i := 1; i < len(stops); i++ {
		a, b := stops[i-1], stops[i]
		if p <= b.Position {
			span := b.Position - a.Position
			if span <= 0 {
				return b.Color
			}
			f := (p - a.Position) / span
			return color.RGBA{
				R: lerp8(a.Color.R, b.Color.R, f),
				G: lerp8(a.Color.G, b.Color.G, f),
				B: lerp8(a.Color.B, b.Color.B, f),
				A: 255,
			}
		}
	}
	return stops[len(stops)-1].Color
}

func lerp8(a, b uint8, f float64) uint8 {
	return uint8(float64(a) + (float64(b)-float64(a))*f + 0.5)
}

func dimRGBA(c color.RGBA, k float64) color.RGBA {
	return color.RGBA{R: uint8(float64(c.R) * k), G: uint8(float64(c.G) * k), B: uint8(float64(c.B) * k), A: 255}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
