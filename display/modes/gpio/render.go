package gpio

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/modes/gpio/source"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/led"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// BuildView constructs a full style.ViewData for the GPIO mode, using the current policy
// and the provided TextHints for adaptive layout.
// The warnings parameter carries hardware pin notices; with no pins, the first
// warning is shown in place of "GPIO unavailable".
//
// Dispatch flow: style.ResolveStyle picks the style that fits the region
// (panel alias, then fitness) → Build(snapshot, ctx). source.SnapshotOf
// resolves the policy's colors into the snapshot, so styles never read it.
//
// Framework pattern demonstrated: Registry-based dispatch with accent color integration.
func BuildView(pins []gpiomgr.PinState, hints textlayout.TextHints, warnings []string) style.ViewData {
	if len(pins) == 0 {
		msg := "GPIO unavailable"
		if len(warnings) > 0 && warnings[0] != "" {
			msg = warnings[0]
		}
		return modekit.Message(style.NewStyleContext(hints, style.NoDecor()), msg)
	}

	// Registry-based dispatch: alias → fitness. The mode has one view, so there
	// is no sub-style to choose.
	res := style.ResolveStyle(gpioRegistry, hints, "gpio", "")
	return res.Finish(res.Style.Build(source.SnapshotOf(pins, GetPolicy()), res.Context(hints)))
}

// BuildItems returns GPIO mode row text for the primary list screen.
// Each entry is the full string representation of a PinState.
func BuildItems(pins []gpiomgr.PinState) []string {
	items := make([]string, len(pins))
	for i, p := range pins {
		items[i] = p.String()
	}
	return items
}

// BuildItemsTruncated returns GPIO mode rows truncated to the given max character width.
func BuildItemsTruncated(pins []gpiomgr.PinState, maxChars int) []string {
	items := make([]string, len(pins))
	for i, p := range pins {
		s := p.String()
		if maxChars > 0 && len(s) > maxChars {
			s = s[:maxChars]
		}
		items[i] = s
	}
	return items
}

// BuildColors returns a Colors slice mapping pin levels to accent-derived colors.
// HIGH pins receive the active palette color; LOW pins receive the inactive color.
// If colorEnabled is false, returns nil.
//
// Framework pattern demonstrated: FGColor integration — pin-level color
// mapping using the shared color palette.
func BuildColors(pins []gpiomgr.PinState, colorEnabled bool) []color.Color {
	states := make([]bool, len(pins))
	for i, p := range pins {
		states[i] = bool(p.Level)
	}
	return sharedcolor.BuildSlice(states, sharedcolor.GPIOPalette, colorEnabled)
}

// BuildSprites returns sprites for output-mode pins using the Compositor pattern.
// Input-only pins do not receive a sprite.
// The sprite is positioned at the pin's text row via bridge.CellToPixel
// (measured with m), in world pixels.
//
// Framework pattern demonstrated: Compositor — widget sprite compositing with
// conditional inclusion based on pin mode.
func BuildSprites(pins []gpiomgr.PinState, bridge layout.LayoutCalculator, m layout.Metrics) []widgets.Sprite {
	rowHeight := m.RowHeight()
	diameter := led.DiameterForRow(rowHeight)

	ctx := widgets.SuppressionContext{
		AvailableWidth:  diameter,
		AvailableHeight: rowHeight * len(pins),
	}
	comp := widgets.NewCompositor(ctx)

	for i, p := range pins {
		state := led.Off
		if p.Level {
			state = led.On
		}
		comp.AddIf(p.Mode == gpiomgr.ModeOutput, led.New(led.Config{
			State:      state,
			Brightness: -1.0,
			Diameter:   diameter,
			Bounds:     image.Rectangle{Min: bridge.CellToPixel(layout.Cell{Row: i}, m)},
			Foreground: ColorHigh,
		}))
	}
	if len(comp.Sprites()) == 0 {
		return nil
	}
	return comp.Sprites()
}

// BuildIconGrid returns sprites arranged as a grid of LED indicators for "icons" style.
// Each pin gets an LED sprite (On for HIGH, Off for LOW) arranged in row-major order
// within the given panel bounds.
//
// Framework pattern demonstrated: Compositor — grid-based widget sprite compositing
// with dynamic column computation.
func BuildIconGrid(pins []gpiomgr.PinState, pixelWidth, pixelHeight, glyphWidth, glyphHeight int) []widgets.Sprite {
	// Icon cell size based on glyph metrics (minimum 8x8).
	cellW := glyphWidth
	if cellW < 8 {
		cellW = 8
	}
	cellH := glyphHeight
	if cellH < 8 {
		cellH = 8
	}

	cols := 1
	if pixelWidth > 0 && cellW > 0 {
		cols = pixelWidth / cellW
	}
	if cols < 1 {
		cols = 1
	}

	diameter := cellW
	if cellH < diameter {
		diameter = cellH
	}

	ctx := widgets.SuppressionContext{
		AvailableWidth:  pixelWidth,
		AvailableHeight: pixelHeight,
	}
	comp := widgets.NewCompositor(ctx)

	for i, p := range pins {
		row := i / cols
		col := i % cols
		x := col * cellW
		y := row * cellH

		// Stop if we're past the vertical bounds.
		if pixelHeight > 0 && y+cellH > pixelHeight {
			break
		}

		state := led.Off
		if p.Level {
			state = led.On
		}
		fg := ColorLow
		if p.Level {
			fg = ColorHigh
		}
		comp.Add(led.New(led.Config{
			State:      state,
			Brightness: -1.0,
			Diameter:   diameter,
			Bounds:     image.Rectangle{Min: image.Pt(x, y)},
			Foreground: fg,
		}))
	}
	return comp.Sprites()
}

// Summary reports compact counters for small secondary displays.
// Returns total pin count, output pin count, and HIGH pin count.
func Summary(pins []gpiomgr.PinState) (count, outputs, high int) {
	count = len(pins)
	for _, p := range pins {
		if p.Mode == gpiomgr.ModeOutput {
			outputs++
		}
		if p.Level {
			high++
		}
	}
	return count, outputs, high
}
