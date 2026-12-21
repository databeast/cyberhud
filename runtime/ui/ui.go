// Package ui is the runtime's bridge between regions and their modes: the
// region renderer that draws each region's active mode instance every frame,
// the input dispatcher that turns gestures into mode actions, the mode sync
// used for the shutdown takeover, and Display, which builds a panel's regions
// and renderer together.
package ui

import (
	"image/color"
)

// Colors used throughout the UI.
var (
	colBackground = color.RGBA{R: 0x00, G: 0x00, B: 0x1A, A: 0xFF} // dark navy
	colHighlight  = color.RGBA{R: 0x00, G: 0x7A, B: 0xCC, A: 0xFF} // bright blue
	colText       = color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF} // white
	colBlack      = color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xFF} // pure black (monochrome text on bright bg)
)

const defaultRowHeight = 10
