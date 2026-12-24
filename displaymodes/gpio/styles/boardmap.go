package styles

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/displaymodes/gpio/source"
	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/led"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// boardMapMinPadPitch is the smallest per-column pitch (px) at which a 20-column
// pin strip still reads as distinct pads rather than a smear. On a ~230 PPI 4"
// panel this is roughly a 3mm cell — the floor below which the map stops being
// legible and the caller should fall back to the text list instead.
const boardMapMinPadPitch = 18

// boardMapFits reports whether a panel is roomy enough for a plain style to
// draw the 40-pin strip instead of the list: 20 pin pairs along its long side
// and 2 across its short side (as buildBoardMap lays them out), each cell at
// least the minimum pitch. Smaller panels get the list; the "map" sub-style
// draws the strip on them regardless.
func boardMapFits(availW, availH int) bool {
	if availW <= 0 || availH <= 0 {
		return false
	}
	long, short := max(availW, availH), min(availW, availH)
	return long/20 >= boardMapMinPadPitch && short/2 >= boardMapMinPadPitch
}

// busHue assigns each bus family a distinct accent so adjacent bus clusters read
// as colored regions of the board. Standalone driven pins use the generic GPIO
// active color; everything else is resolved by the caller.
func busHue(bus string) color.RGBA {
	switch bus {
	case "SPI0", "SPI1":
		return sharedcolor.Lookup("cyan")
	case "I2C1", "I2C0":
		return sharedcolor.Lookup("amber")
	case "UART0", "UART1":
		return sharedcolor.Lookup("emerald")
	default: // PWM, PCM, GPCLK, and any other recognized bus
		return sharedcolor.Lookup("white")
	}
}

// buildBoardMap renders the physical 40-pin connector as a label-free live map:
// 20 pin pairs at true board positions, lit by what each pin is doing.
// Position carries identity (no text on pads survives a 4" panel), so the
// answer to "where is SPI0 up?" is simply the cluster glowing at pins
// 19/21/23/24/26. It is the plain view on a roomy panel, and the "map"
// sub-style's view on any panel, at whatever pitch the panel allows: a tall
// panel stands the header on its side.
//
// Pad vocabulary (all visual, no glyphs):
//   - bus pin        → filled, bus hue, glow (live by definition)
//   - cycling pin    → filled rounded square, accent (in or out)
//   - output HIGH    → filled, accent, glow
//   - output LOW     → filled, dimmed accent (present but quiet)
//   - input          → hollow (border only) so "sensing" differs from "driving"
//   - unconfigured   → tiny dim ghost dot (the socket is there, doing nothing)
//   - power          → muted square (orientation landmark)
//   - ground         → muted diamond (orientation landmark)
func buildBoardMap(snap GpioSnapshot, ctx style.StyleContext) style.ViewData {
	bridge := ctx.Layout(0)
	availW := bridge.AvailableContentWidth()
	availH := bridge.AvailableContentHeight()
	if availW == 0 || availH == 0 {
		return style.ViewData{}
	}

	wOriginX, wOriginY := bridge.ContentOrigin()
	pads, _ := source.BoardPads(snap.Pins)

	// The header is 20 pin pairs: physical pins advance 2 per pair (1/2,
	// 3/4, …), odd pins on one side, even on the other. A landscape panel lays
	// the pairs out as 20 columns of 2 rows, odd pins on top; a portrait one
	// as 20 rows of 2 columns, odd pins on the left, the way the connector
	// stands on its side.
	portrait := availH > availW
	cols, rows := 20, 2
	if portrait {
		cols, rows = 2, 20
	}
	colPitch := availW / cols
	rowPitch := availH / rows

	// Pad diameter: fill most of the smaller cell dimension, leaving a gap so
	// adjacent pads read as separate. Cap so pads don't become absurd blobs on
	// a very large panel; the LED widget draws nothing below 3px.
	cell := min(colPitch, rowPitch)
	diameter := min(max(cell*3/4, 3), 40)
	ghostDiameter := max(diameter/2, 3)
	// Small pads get a 1px ring, so a hollow input pad stays hollow, and no
	// glow, which would merge neighbours into a smear.
	ring := 2
	if diameter < 8 {
		ring = 1
	}
	glow := snap.Color && diameter >= 10

	// Center the pad block in the available area.
	originX := int(wOriginX) + max((availW-cols*colPitch)/2, 0)
	originY := int(wOriginY) + max((availH-rows*rowPitch)/2, 0)

	accent := snap.Accent
	mutedCol := sharedcolor.GPIOPalette.Inactive // grey for power/ground landmarks
	ghostCol := sharedcolor.Dim(mutedCol)

	suppCtx := widgets.SuppressionContext{AvailableWidth: availW, AvailableHeight: availH}
	comp := widgets.NewCompositor(suppCtx)

	for _, pad := range pads {
		// Physical pin p is pair (p-1)/2; odd pins on the first side, even on
		// the second.
		col, row := (pad.Phys-1)/2, (pad.Phys-1)%2
		if portrait {
			col, row = row, col
		}
		cx := originX + col*colPitch + (colPitch-diameter)/2
		cy := originY + row*rowPitch + (rowPitch-diameter)/2

		cfg := led.Config{
			Brightness: -1.0,
			Diameter:   diameter,
			Bounds:     image.Rectangle{Min: image.Pt(cx, cy)},
		}

		switch pad.Class {
		case source.ClassPower:
			cfg.Shape = led.Square
			cfg.State = led.Off
			cfg.Foreground = mutedCol
			cfg.BorderWidth = 1
			cfg.BorderColor = mutedCol

		case source.ClassGround:
			cfg.Shape = led.Diamond
			cfg.State = led.Off
			cfg.Foreground = mutedCol
			cfg.BorderWidth = 1
			cfg.BorderColor = mutedCol

		default: // ClassGPIO
			if !pad.Configured && pad.Bus == "" {
				// Unconfigured: ghost dot — present but doing nothing.
				cfg.Diameter = ghostDiameter
				cfg.Bounds = image.Rectangle{Min: image.Pt(
					originX+col*colPitch+(colPitch-ghostDiameter)/2,
					originY+row*rowPitch+(rowPitch-ghostDiameter)/2,
				)}
				cfg.State = led.Off
				cfg.Foreground = ghostCol
				break
			}

			// Determine the pad's hue.
			hue := accent
			if pad.Bus != "" {
				hue = busHue(pad.Bus)
			}
			if !snap.Color {
				hue = accent // mono: renderer drops color anyway; keep bright
			}

			switch {
			case pad.Bus != "":
				// Live bus member: filled, bus hue, glowing cluster.
				cfg.Shape = led.Circle
				cfg.State = led.On
				cfg.Foreground = hue
				cfg.GlowEnabled = glow
			case pad.Cycling:
				// Cycling pin: a filled rounded square, so it reads as cycling
				// rather than as whichever level the frame caught.
				cfg.Shape = led.RoundedSquare
				cfg.State = led.On
				cfg.Foreground = hue
			case pad.Mode == gpiomgr.ModeInput:
				// Input: hollow ring so "sensing" reads differently from "driving".
				cfg.Shape = led.Circle
				cfg.State = led.Off
				cfg.Foreground = hue
				cfg.BorderWidth = ring
				cfg.BorderColor = hue
			case pad.Mode == gpiomgr.ModeOutput && pad.Level:
				// Driven HIGH: filled, bright, glowing — your program acting.
				cfg.Shape = led.Circle
				cfg.State = led.On
				cfg.Foreground = hue
				cfg.GlowEnabled = glow
			default:
				// Driven LOW (or configured-but-low): present but quiet.
				cfg.Shape = led.Circle
				cfg.State = led.Off
				cfg.Foreground = sharedcolor.Dim(hue)
			}
		}

		comp.Add(led.New(cfg))
	}

	return style.ViewData{
		Sprites: comp.Sprites(),
	}
}
