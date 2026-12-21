package styles

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/modes/clock/source"
	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/style/layout"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/led"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/display/widgets/sparkline"
)

// Persistent widget instances for the clock mode. These survive across frames
// and are reconfigured each frame through SetConfig before being
// passed to the Compositor.
var (
	clockLEDWidget         = led.New(led.Config{State: led.Off, Diameter: 6, Brightness: -1.0, Bounds: image.Rect(0, 0, 6, 6)})
	clockProgressBarWidget = progressbar.New(progressbar.Config{Bounds: image.Rect(0, 0, 10, 4)})
	clockSparklineWidget   = sparkline.New(sparkline.Config{Style: sparkline.Bar, Bounds: image.Rect(0, 0, 10, 8)})
)

// appendClockWidgets appends LED, progress bar, and sparkline sprites to the
// ViewData, and reports the clock's foreground color as the border accent.
// Called from within each style's Build() method. The border frame itself is
// the framework's (see the clock's border default in package clock).
//
// The bridge parameter is the style's self-constructed LayoutBridge — this
// function does NOT construct its own layout. All positioning uses
// layout.ContentOrigin() as base.
//
// Uses the Compositor pattern with SuppressOnSlow rule for LED/progressbar.
// The sparkline daybar is not suppressed on slow panels (changes at minute granularity).
func appendClockWidgets(vd *style.ViewData, bridge layout.LayoutCalculator, hints textlayout.TextHints, v source.View, reqs style.SurfaceRequirements) {
	effectiveW := bridge.AvailableContentWidth()
	effectiveH := bridge.AvailableContentHeight()

	if v.Colored {
		vd.Accent = sharedcolor.AccentOf(v.Accent)
	}

	// Construct SuppressionContext from bridge geometry.
	isSlow := !reqs.Capability.Fast()
	ctx := widgets.SuppressionContext{
		Slow:            isSlow,
		AvailableWidth:  effectiveW,
		AvailableHeight: effectiveH,
	}

	// Create Compositor with SuppressOnSlow rule.
	comp := widgets.NewCompositor(ctx, widgets.SuppressOnSlow())

	// --- LED widget ---
	showLED := v.ShowLED && !v.ShowSeconds && effectiveW >= 6
	if showLED {
		showLED = configureLEDWidget(vd, v, effectiveW, hints)
	}
	comp.AddIf(showLED, clockLEDWidget)

	// --- Progress bar widget ---
	showProgressBar := v.SecondsBar != source.SecondsBarNone && effectiveH >= 48
	if showProgressBar {
		configureProgressBarWidget(v, effectiveW, effectiveH)
	}
	comp.AddIf(showProgressBar, clockProgressBarWidget)

	// --- Sparkline daybar widget ---
	showDaybar := v.ShowDaybar && hints.PixelHeight >= 128
	if showDaybar {
		configureSparklineWidget(v, effectiveW, hints.PixelHeight)
	}

	// Collect sprites from the suppression-aware compositor.
	vd.Sprites = append(vd.Sprites, comp.Sprites()...)

	// Sparkline uses a separate compositor without SuppressOnSlow since it is
	// not suppressed on slow panels (changes at minute granularity only).
	if showDaybar {
		sparkComp := widgets.NewCompositor(ctx)
		sparkComp.Add(clockSparklineWidget)
		vd.Sprites = append(vd.Sprites, sparkComp.Sprites()...)
	}
}

// configureLEDWidget reconfigures the persistent LED widget instance for the
// current frame. Returns false if the LED should be suppressed due to text
// collision. The LED is positioned at the top-right of the effective content area.
func configureLEDWidget(vd *style.ViewData, v source.View, effectiveW int, hints textlayout.TextHints) bool {
	const ledSize = 6

	// LED position: top-right of effective area.
	ledX := effectiveW - ledSize
	ledY := 0

	// LED bounding rectangle (relative to content area origin).
	ledRect := image.Rect(ledX, ledY, ledX+ledSize, ledY+ledSize)

	// Check intersection with text rows. If any row overlaps, suppress LED.
	if ledIntersectsTextRows(ledRect, vd, hints) {
		return false
	}

	// Determine LED state based on current second.
	state := led.On
	if v.Now.Second()%2 != 0 {
		state = led.Off
	}

	// Reconfigure the persistent LED widget with current frame parameters.
	clockLEDWidget.SetConfig(led.Config{
		State:      state,
		Brightness: -1.0,
		Diameter:   ledSize,
		Bounds:     image.Rect(ledX, ledY, ledX+ledSize, ledY+ledSize),
	})

	return true
}

// foreground is the widgets' drawing color: the accent when the policy asks
// for one, else white.
func foreground(v source.View) color.RGBA {
	if v.Colored {
		return v.Accent
	}
	return color.RGBA{R: 255, G: 255, B: 255, A: 255}
}

// configureProgressBarWidget reconfigures the persistent progress bar widget
// for the current frame. Positioned at bottom (horizontal) or bottom-right (pie)
// of the effective content area.
func configureProgressBarWidget(v source.View, effectiveW, effectiveH int) {
	value := float64(v.Now.Second()) / 60.0
	fg := foreground(v)
	bg := color.RGBA{R: 0, G: 0, B: 0, A: 255}

	var cfg progressbar.Config

	switch v.SecondsBar {
	case "horizontal":
		// Position at bottom of effective area, height=4, width=effectiveWidth.
		cfg = progressbar.Config{
			Style:      progressbar.Linear,
			Value:      value,
			Bounds:     image.Rect(0, effectiveH-4, effectiveW, effectiveH),
			Foreground: fg,
			Background: bg,
		}
	case "pie":
		// Position at bottom-right corner, diameter=16.
		diameter := 16
		cfg = progressbar.Config{
			Style:      progressbar.Pie,
			Value:      value,
			Bounds:     image.Rect(effectiveW-diameter, effectiveH-diameter, effectiveW, effectiveH),
			Foreground: fg,
			Background: bg,
		}
	default:
		return
	}

	clockProgressBarWidget.SetConfig(cfg)
}

// configureSparklineWidget reconfigures the persistent sparkline widget for the
// current frame. Positioned at the bottom of the panel area.
func configureSparklineWidget(v source.View, effectiveWidth, panelHeight int) {
	// Data: fraction of the local day elapsed as single-element array.
	dayProgress := float64(v.Local.Hour()*60+v.Local.Minute()) / 1440.0
	data := []float64{dayProgress}

	// Sparkline foreground: the accent at 30% brightness (each RGB channel
	// multiplied by 0.30, truncated), or white on a panel without one.
	fg := foreground(v)
	if v.Colored {
		fg = color.RGBA{
			R: uint8(int(float64(fg.R) * 0.30)),
			G: uint8(int(float64(fg.G) * 0.30)),
			B: uint8(int(float64(fg.B) * 0.30)),
			A: 255,
		}
	}

	// Position: bottom of panel minus 12px for y, with specified dimensions.
	y := panelHeight - 12
	bounds := image.Rect(0, y, effectiveWidth, y+8)

	clockSparklineWidget.SetConfig(sparkline.Config{
		Data:       data,
		Style:      sparkline.Bar,
		Bounds:     bounds,
		Foreground: fg,
		Background: color.RGBA{0, 0, 0, 0}, // Transparent background.
	})
}

// ledIntersectsTextRows checks whether the LED's bounding rectangle overlaps
// with any text row's bounding rectangle. Row positions come from the view's
// TextBlock, sized with the region's body-face metrics.
func ledIntersectsTextRows(ledRect image.Rectangle, vd *style.ViewData, hints textlayout.TextHints) bool {
	rows := vd.Text.Rows
	if len(rows) == 0 {
		return false
	}

	// Use tier catalog metrics from hints for all rows (single-tier mode).
	metrics := defaultMetrics(hints)

	spacing := 0
	if len(rows) > 1 {
		spacing = 1
	}

	// Check each row's bounding rectangle against the LED rect. ledRect and the
	// row rects are both in the TTY-block frame (content-origin relative), so the
	// comparison stays in that space — no conversion to world pixels here.
	currentY := int(vd.Text.OffsetY)
	for _, r := range rows {
		rowX := int(r.X)
		rowWidth := metrics.GlyphAdvance * len(r.Text)
		rowHeight := metrics.RowHeight

		rowRect := image.Rect(rowX, currentY, rowX+rowWidth, currentY+rowHeight)

		if ledRect.Overlaps(rowRect) {
			return true
		}

		currentY += rowHeight + spacing
	}

	return false
}

// defaultMetrics returns the region's body-face metrics, the fallback when
// the font ID cannot be resolved from the registry.
func defaultMetrics(hints textlayout.TextHints) font.Metrics {
	b := hints.Baseline()
	return font.Metrics{
		GlyphWidth:   b.GlyphWidth,
		GlyphHeight:  b.GlyphHeight,
		GlyphAdvance: b.GlyphAdvance,
		RowHeight:    b.RowHeight,
	}
}
